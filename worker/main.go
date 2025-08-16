package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
	"bytes"
	"io"
	"net/http"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB
var rdb *redis.Client

type ErrorLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Message    string    `json:"message"`
	Stacktrace string    `json:"stacktrace"`
	Status     string    `json:"status"`
	Resolution string    `json:"resolution"`
	CreatedAt  time.Time `json:"created_at"`
}

func main() {
	durl := os.Getenv("DATABASE_URL")
	if durl == "" {
		durl = "postgres://postgres:postgres@localhost:5432/errorfix"
	}
	raddr := os.Getenv("REDIS_ADDR")
	if raddr == "" {
		raddr = "localhost:6379"
	}

	var err error
	db, err = gorm.Open(postgres.Open(durl), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&ErrorLog{})

	rdb = redis.NewClient(&redis.Options{Addr: raddr})
	ctx := context.Background()

	for {
		// BRPOP with timeout
		res, err := rdb.BRPop(ctx, 5*time.Second, "jobs").Result()
		if err != nil {
			if err == redis.Nil {
				// timeout - continue
				continue
			}
			fmt.Println("redis brpop error:", err)
			time.Sleep(2 * time.Second)
			continue
		}
		if len(res) < 2 {
			continue
		}
		var job map[string]interface{}
		if err := json.Unmarshal([]byte(res[1]), &job); err != nil {
			fmt.Println("invalid job payload", err)
			continue
		}
		fmt.Println("job popped:", res[1])
		idf, ok := job["id"]
		if !ok {
			fmt.Println("job missing id")
			continue
		}
		id := uint(idf.(float64))
		processJob(ctx, id)
	}
}

func processJob(ctx context.Context, id uint) {
	var el ErrorLog
	if err := db.First(&el, id).Error; err != nil {
		fmt.Println("job: record not found", id)
		return
	}

	fmt.Println("processing job id:", id)

	// mark as analyzing so UI/refresh doesn't retrigger analysis
	el.Status = "analyzing"
	db.Save(&el)

	// perform analysis
	resolution := analyze(el.Message, el.Stacktrace)
	el.Resolution = resolution
	el.Status = "analyzed"
	db.Save(&el)
	fmt.Println("analyzed", id)
}

func analyze(message, stack string) string {
	prompt := fmt.Sprintf("You are an assistant that analyzes error logs.\nMessage:\n%s\n\nStacktrace:\n%s\n\nProvide a short analysis and suggested fix.", message, stack)

	if oll := os.Getenv("OLLAMA_URL"); oll != "" {
		var lastErr error
		for i := 0; i < 3; i++ {
			out, err := callOllama(oll, prompt)
			if err == nil {
				return "[ollama] " + out
			}
			lastErr = err
			fmt.Println("callOllama attempt", i+1, "error:", err)
			// exponential backoff: 1s, 2s, 4s
			time.Sleep(time.Duration(1<<i) * time.Second)
		}
		fmt.Println("callOllama failed after retries:", lastErr)
	}
	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		if out, err := callOpenAI(key, prompt); err == nil {
			return "[openai] " + out
		} else {
			fmt.Println("callOpenAI error:", err)
		}
	}
	return fmt.Sprintf("[fallback] Worker quick analysis: message '%s' stacklen %d", message, len(stack))
}

func callOllama(baseURL, prompt string) (string, error) {
	url := fmt.Sprintf("%s/api/generate", baseURL)
	body := map[string]interface{}{"model": os.Getenv("OLLAMA_MODEL")}
	if body["model"] == nil || body["model"] == "" {
		body["model"] = "llama2"
	}
	body["prompt"] = prompt
	b, _ := json.Marshal(body)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama error: %s", string(data))
	}

	// Ollama streams JSON chunks; accumulate "response" fields until done==true
	scanner := bufio.NewScanner(resp.Body)
	var bldr strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		// remove optional "data: " prefix
		if strings.HasPrefix(line, "data: ") {
			line = strings.TrimPrefix(line, "data: ")
		}
		parts := []string{line}
		if strings.Contains(line, "}{") {
			parts = splitConcatenatedJSON(line)
		}
		for _, p := range parts {
			var chunk map[string]interface{}
			if err := json.Unmarshal([]byte(p), &chunk); err != nil {
				// ignore parse errors and continue
				continue
			}
			if respPart, ok := chunk["response"].(string); ok {
				bldr.WriteString(respPart)
			}
			if done, ok := chunk["done"].(bool); ok && done {
				return strings.TrimSpace(bldr.String()), nil
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	// stream ended without explicit done
	return strings.TrimSpace(bldr.String()), nil
}

// splitConcatenatedJSON splits naive concatenated objects like "}{" into valid JSON pieces
func splitConcatenatedJSON(s string) []string {
	var out []string
	i := 0
	for {
		j := strings.Index(s[i:], "}{")
		if j == -1 {
			out = append(out, s[i:])
			break
		}
		out = append(out, s[i:i+j+1])
		i = i + j + 1
	}
	return out
}

func callOpenAI(apiKey, prompt string) (string, error) {
	url := "https://api.openai.com/v1/chat/completions"
	payload := map[string]interface{}{
		"model": "gpt-3.5-turbo",
		"messages": []map[string]string{{"role": "user", "content": prompt}},
		"max_tokens": 300,
	}
	b, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("openai error: %s", string(data))
	}
	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err == nil {
		if choices, ok := out["choices"].([]interface{}); ok && len(choices) > 0 {
			if ch, ok := choices[0].(map[string]interface{}); ok {
				if msg, ok := ch["message"].(map[string]interface{}); ok {
					if cont, ok := msg["content"].(string); ok {
						return cont, nil
					}
				}
			}
		}
	}
	return string(data), nil
}

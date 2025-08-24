package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"bytes"
	"os/exec"
	"io"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// helper to send slack webhook from backend (reuse worker implementation style)
func sendSlackNotification(ctx context.Context, channel, text string) error {
	webhook := os.Getenv("SLACK_WEBHOOK_URL")
	if webhook == "" {
		return fmt.Errorf("no slack webhook")
	}
	payload := map[string]interface{}{"text": text}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, "POST", webhook, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		d, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("slack error: %s", string(d))
	}
	return nil
}

var (
	db  *gorm.DB
	rdb *redis.Client
)

// ErrorLog is a persisted error report
type ErrorLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Message    string    `json:"message"`
	Stacktrace string    `json:"stacktrace"`
	Status     string    `json:"status" gorm:"default:'new'"`
	Resolution string    `json:"resolution"`
	Count      int       `json:"count" gorm:"default:1"`
	UserID     *uint     `json:"user_id"`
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

	// migrations
	db.AutoMigrate(&ErrorLog{})
	db.AutoMigrate(&User{})
	db.AutoMigrate(&Settings{})
	// additional models (user/settings) are migrated in their packages/files

	rdb = redis.NewClient(&redis.Options{Addr: raddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		fmt.Println("warning: redis ping failed:", err)
	}

	r := gin.Default()

	// Configure CORS so the React frontend (served from host) can call the API
	r.Use(func() gin.HandlerFunc {
		// lazy import to avoid adding a new package variable block
		imported := false
		_ = imported
		return func(c *gin.Context) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, DELETE")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(204)
				return
			}
			c.Next()
		}
	}())

	// public endpoints
	r.POST("/log", postLog)
	// Note: listing and fixing logs require authentication and are registered
	// on the authenticated group below to prevent anonymous access.

	// auth & settings
	r.POST("/auth/register", register)
	r.POST("/auth/login", login)

	// protected endpoints (require JWT)
	auth := r.Group("/")
	auth.Use(AuthMiddleware())
	// protected log operations
	auth.GET("/logs", getLogs)
	auth.POST("/fix/:id", fixLog)
	auth.DELETE("/logs/:id", deleteLog)
	// user settings
	auth.GET("/settings", getSettings)
	auth.POST("/settings", postSettings)
	// admin actions
	auth.POST("/admin/scan", runSecretScan)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}

func postLog(c *gin.Context) {
	var payload struct {
		Message    string `json:"message"`
		Stacktrace string `json:"stacktrace"`
	}
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	// Check for existing similar error (simple dedupe by message+stacktrace)
	var existing ErrorLog
	if err := db.Where("message = ? AND stacktrace = ?", payload.Message, payload.Stacktrace).First(&existing).Error; err == nil {
		existing.Count += 1
		db.Save(&existing)
		c.JSON(http.StatusOK, existing)
		return
	}

	el := ErrorLog{Message: payload.Message, Stacktrace: payload.Stacktrace, Status: "new", CreatedAt: time.Now(), Count: 1}
	if err := db.Create(&el).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
		return
	}

	// enqueue job for deep analysis
	job := map[string]interface{}{"id": el.ID}
	b, _ := json.Marshal(job)
	rdb.LPush(context.Background(), "jobs", b)

	// send slack notification if configured (best-effort)
	go func(e ErrorLog) {
		if webhook := os.Getenv("SLACK_WEBHOOK_URL"); webhook != "" {
			// reuse worker integration helper
			_ = sendSlackNotification(context.Background(), "#errors", fmt.Sprintf("New error logged: %d %s", e.ID, e.Message))
		}
	}(el)

	c.JSON(http.StatusOK, el)
}

func deleteLog(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&ErrorLog{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}

func getLogs(c *gin.Context) {
	var logs []ErrorLog
	db.Order("id desc").Find(&logs)
	c.JSON(http.StatusOK, logs)
}

func fixLog(c *gin.Context) {
	id := c.Param("id")
	var el ErrorLog
	if err := db.First(&el, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	// perform quick analysis (sync)
	resolution := analyze(el.Message, el.Stacktrace)
	el.Resolution = resolution
	el.Status = "resolved"
	db.Save(&el)
	c.JSON(http.StatusOK, el)
}

// runSecretScan executes the lightweight secret scanner script and returns output
func runSecretScan(c *gin.Context) {
	// ensure script exists
	path := "./scripts/secret_scan.sh"
	if _, err := os.Stat(path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "scan script not found"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path)
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "scan timed out"})
		return
	}
	if err != nil {
		// still return output for debugging
		c.JSON(http.StatusOK, gin.H{"output": string(out), "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"output": string(out)})
}

// analyze is a small LLM stub that will prefer real integrations if configured
func analyze(message, stack string) string {
	// Build a prompt
	prompt := fmt.Sprintf("You are an assistant that analyzes error logs.\nMessage:\n%s\n\nStacktrace:\n%s\n\nProvide a short analysis and suggested fix.", message, stack)

	// Prefer Ollama if available
	if oll := os.Getenv("OLLAMA_URL"); oll != "" {
		// optionally wait for Ollama readiness to avoid fallback when model is loading
		if os.Getenv("OLLAMA_WAIT") != "0" {
			_ = waitOllamaReady(oll, os.Getenv("OLLAMA_MODEL"), 60*time.Second)
		}
		var lastErr error
		for i := 0; i < 3; i++ {
			out, err := callOllama(oll, prompt)
			if err == nil {
				return "[ollama] " + out
			}
			lastErr = err
			fmt.Println("backend callOllama attempt", i+1, "error:", err)
			time.Sleep(time.Duration(1<<i) * time.Second)
		}
		fmt.Println("backend callOllama failed after retries:", lastErr)
	}

	// Fallback to OpenAI if API key present
	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		if out, err := callOpenAI(key, prompt); err == nil {
			return "[openai] " + out
		}
	}

	// heuristic fallback
	if message == "" && stack == "" {
		return "[fallback] No data to analyze"
	}
	return fmt.Sprintf("[fallback] Potential cause: %s | Quick suggestion: inspect stacktrace length %d", message, len(stack))
}

// waitOllamaReady polls the Ollama generate endpoint until it responds, or timeout.
func waitOllamaReady(baseURL, model string, timeout time.Duration) error {
	if model == "" {
		model = os.Getenv("OLLAMA_MODEL")
		if model == "" {
			model = "llama2"
		}
	}
	url := fmt.Sprintf("%s/api/generate", baseURL)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		payload := map[string]interface{}{"model": model, "prompt": "ping", "max_tokens": 1}
		b, _ := json.Marshal(payload)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		cancel()
		if err == nil && resp != nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return nil
			}
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("ollama did not become ready in %s", timeout)
}

// callOllama sends the prompt to an Ollama server (simple JSON request) and returns text
func callOllama(baseURL, prompt string) (string, error) {
	// POST to Ollama and stream-assemble response chunks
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

	scanner := bufio.NewScanner(resp.Body)
	var bldr strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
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

// callOpenAI sends a chat completion request to OpenAI and returns the assistant reply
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

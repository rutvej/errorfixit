package main

import (
    "bytes"
    "context"
    "encoding/base64"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"
    "strings"
    "time"
)

// createGitHubPR uses the GitHub REST API (no extra deps) to create a branch, add a file, and open a PR.
func createGitHubPR(ctx context.Context, repo, branch, title, body, patch string) (string, error) {
    token := os.Getenv("GITHUB_TOKEN")
    if token == "" {
        return "", fmt.Errorf("no GITHUB_TOKEN configured")
    }
    parts := strings.Split(repo, "/")
    if len(parts) != 2 {
        return "", fmt.Errorf("invalid repo format, expected owner/repo")
    }
    owner := parts[0]
    name := parts[1]

    client := &http.Client{Timeout: 30 * time.Second}
    // 1) get repo to find default branch
    req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, name), nil)
    req.Header.Set("Authorization", "token "+token)
    resp, err := client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    if resp.StatusCode != 200 {
        d, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("github repo fetch failed: %s", string(d))
    }
    var repoInfo map[string]interface{}
    _ = json.NewDecoder(resp.Body).Decode(&repoInfo)
    baseBranch := "main"
    if db, ok := repoInfo["default_branch"].(string); ok && db != "" {
        baseBranch = db
    }

    // 2) get base branch ref
    req, _ = http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://api.github.com/repos/%s/%s/git/ref/heads/%s", owner, name, baseBranch), nil)
    req.Header.Set("Authorization", "token "+token)
    resp, err = client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode != 200 { d, _ := io.ReadAll(resp.Body); return "", fmt.Errorf("git ref fetch failed: %s", string(d)) }
    var refInfo map[string]interface{}
    _ = json.NewDecoder(resp.Body).Decode(&refInfo)
    obj := refInfo["object"].(map[string]interface{})
    baseSha := obj["sha"].(string)

    // 3) create new ref
    branchName := fmt.Sprintf("auto-fix-%d", time.Now().Unix())
    refPayload := map[string]string{"ref": "refs/heads/" + branchName, "sha": baseSha}
    rb, _ := json.Marshal(refPayload)
    req, _ = http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("https://api.github.com/repos/%s/%s/git/refs", owner, name), bytes.NewReader(rb))
    req.Header.Set("Authorization", "token "+token)
    req.Header.Set("Content-Type", "application/json")
    resp, err = client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode >= 400 { d, _ := io.ReadAll(resp.Body); return "", fmt.Errorf("create ref failed: %s", string(d)) }

    // 4) create file under .autofix/
    path := fmt.Sprintf(".autofix/fix-%d.md", time.Now().Unix())
    content := base64.StdEncoding.EncodeToString([]byte(patch))
    filePayload := map[string]interface{}{"message": "Add auto-fix suggestion", "content": content, "branch": branchName}
    fb, _ := json.Marshal(filePayload)
    req, _ = http.NewRequestWithContext(ctx, "PUT", fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, name, path), bytes.NewReader(fb))
    req.Header.Set("Authorization", "token "+token)
    req.Header.Set("Content-Type", "application/json")
    resp, err = client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode >= 400 { d, _ := io.ReadAll(resp.Body); return "", fmt.Errorf("create file failed: %s", string(d)) }

    // 5) create PR
    prPayload := map[string]string{"title": title, "head": branchName, "base": baseBranch, "body": body}
    pb, _ := json.Marshal(prPayload)
    req, _ = http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls", owner, name), bytes.NewReader(pb))
    req.Header.Set("Authorization", "token "+token)
    req.Header.Set("Content-Type", "application/json")
    resp, err = client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode >= 400 { d, _ := io.ReadAll(resp.Body); return "", fmt.Errorf("create pr failed: %s", string(d)) }
    var prResp map[string]interface{}
    _ = json.NewDecoder(resp.Body).Decode(&prResp)
    if html, ok := prResp["html_url"].(string); ok {
        return html, nil
    }
    return "", nil
}

// findRepoFile attempts to locate a likely file path in the GitHub repo by
// fetching the recursive tree for the base branch and matching filename fragments
func findRepoFile(ctx context.Context, repo, branch, filenameFrag string) (string, error) {
    token := os.Getenv("GITHUB_TOKEN")
    if token == "" { return "", fmt.Errorf("no GITHUB_TOKEN") }
    parts := strings.Split(repo, "/")
    if len(parts) != 2 { return "", fmt.Errorf("invalid repo") }
    owner, name := parts[0], parts[1]
    // get tree recursive
    url := fmt.Sprintf("https://api.github.com/repos/%s/%s/git/trees/%s?recursive=1", owner, name, branch)
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    req.Header.Set("Authorization", "token "+token)
    client := &http.Client{Timeout: 30 * time.Second}
    resp, err := client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode != 200 { d, _ := io.ReadAll(resp.Body); return "", fmt.Errorf("tree fetch failed: %s", string(d)) }
    var out map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return "", err }
    if tree, ok := out["tree"].([]interface{}); ok {
        lowerFrag := strings.ToLower(filenameFrag)
        for _, e := range tree {
            if m, ok := e.(map[string]interface{}); ok {
                if path, ok := m["path"].(string); ok {
                    if strings.Contains(strings.ToLower(path), lowerFrag) {
                        return path, nil
                    }
                }
            }
        }
    }
    return "", fmt.Errorf("file not found")
}

// generatePatchUsingLLM fetches the file from GitHub and asks the LLM to produce a suggested fixed file content.
func generatePatchUsingLLM(ctx context.Context, repo, baseBranch, path, errorMsg string) (string, error) {
    token := os.Getenv("GITHUB_TOKEN")
    if token == "" { return "", fmt.Errorf("no GITHUB_TOKEN") }
    parts := strings.Split(repo, "/")
    if len(parts) != 2 { return "", fmt.Errorf("invalid repo") }
    owner, name := parts[0], parts[1]
    url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, name, path, baseBranch)
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    req.Header.Set("Authorization", "token "+token)
    client := &http.Client{Timeout: 30 * time.Second}
    resp, err := client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode != 200 { d, _ := io.ReadAll(resp.Body); return "", fmt.Errorf("content fetch failed: %s", string(d)) }
    var cont map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&cont); err != nil { return "", err }
    contentB64, _ := cont["content"].(string)
    // strip newlines and decode
    contentB64 = strings.ReplaceAll(contentB64, "\n", "")
    decoded, _ := base64.StdEncoding.DecodeString(contentB64)
    fileContent := string(decoded)

    // Build prompt for LLM to produce a new file content that fixes the error
    prompt := fmt.Sprintf("Repository file: %s\nError: %s\nFile content:\n%s\n\nPlease produce a corrected version of the file with only the updated file contents and minimal explanation.", path, errorMsg, fileContent)
    // call the LLM (callOllama is in main package)
    out, err := callOllama(os.Getenv("OLLAMA_URL"), prompt)
    if err != nil { return "", err }
    // Return the LLM's full-file suggestion as the patch
    return out, nil
}

// createJiraIssue creates a Jira issue using Basic auth (JIRA_EMAIL + JIRA_TOKEN) and returns the issue key
func createJiraIssue(ctx context.Context, host, projectKey, summary, description string) (string, error) {
    token := os.Getenv("JIRA_TOKEN")
    email := os.Getenv("JIRA_EMAIL")
    if token == "" || email == "" {
        return "", fmt.Errorf("JIRA_EMAIL or JIRA_TOKEN not configured")
    }
    url := strings.TrimRight(host, "/") + "/rest/api/3/issue"
    payload := map[string]interface{}{
        "fields": map[string]interface{}{
            "project": map[string]string{"key": projectKey},
            "summary": summary,
            "issuetype": map[string]string{"name": "Task"},
            "description": description,
        },
    }
    b, _ := json.Marshal(payload)
    req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
    req.Header.Set("Content-Type", "application/json")
    auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", email, token)))
    req.Header.Set("Authorization", "Basic "+auth)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    if resp.StatusCode != 201 && resp.StatusCode != 200 {
        data, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("jira error: %s", string(data))
    }
    var out map[string]interface{}
    _ = json.NewDecoder(resp.Body).Decode(&out)
    if key, ok := out["key"].(string); ok {
        return key, nil
    }
    return "", nil
}

// sendSlackNotification posts a simple message via an incoming webhook (SLACK_WEBHOOK_URL)
func sendSlackNotification(ctx context.Context, channel, text string) error {
    webhook := os.Getenv("SLACK_WEBHOOK_URL")
    if webhook == "" {
        return fmt.Errorf("no SLACK_WEBHOOK_URL configured")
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
        data, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("slack webhook error: %s", string(data))
    }
    return nil
}

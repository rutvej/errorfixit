package main

import (
    "context"
    "fmt"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
)

func TestSendSlackNotification(t *testing.T) {
    // start a test server to simulate Slack webhook
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != "POST" {
            t.Fatalf("expected POST, got %s", r.Method)
        }
        w.WriteHeader(200)
        fmt.Fprintln(w, `ok`)
    }))
    defer ts.Close()

    os.Setenv("SLACK_WEBHOOK_URL", ts.URL)
    err := sendSlackNotification(context.Background(), "#test", "hello")
    if err != nil {
        t.Fatalf("sendSlackNotification failed: %v", err)
    }
}

func TestCreateJiraIssue(t *testing.T) {
    // simulate Jira host
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != "POST" {
            t.Fatalf("expected POST, got %s", r.Method)
        }
        // basic auth header should be present
        if r.Header.Get("Authorization") == "" {
            t.Fatalf("expected Authorization header")
        }
        w.WriteHeader(201)
        fmt.Fprintln(w, `{"key":"TEST-123"}`)
    }))
    defer ts.Close()

    os.Setenv("JIRA_EMAIL", "u@example.com")
    os.Setenv("JIRA_TOKEN", "token")
    // set host to test server URL (strip trailing path)
    os.Setenv("JIRA_HOST", ts.URL)

    key, err := createJiraIssue(context.Background(), ts.URL, "TEST", "summary", "desc")
    if err != nil {
        t.Fatalf("createJiraIssue failed: %v", err)
    }
    if key == "" {
        t.Fatalf("expected issue key")
    }
}

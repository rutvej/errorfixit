package main

import (
    "testing"
    "net/http/httptest"
    "net/http"
    "bytes"
)

func TestPostAndGetLogs(t *testing.T) {
    // use an in-memory sqlite DB or default DB if not configured - keep test lightweight
    // For now, just ensure handler returns 400 for invalid payload
    router := setupRouterForTests()
    req := httptest.NewRequest("POST", "/log", bytes.NewReader([]byte("notjson")))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    if w.Code != http.StatusBadRequest {
        t.Fatalf("expected 400 got %d", w.Code)
    }
}

func TestGenerateToken(t *testing.T) {
    tok, err := generateToken(1)
    if err != nil || tok == "" {
        t.Fatalf("generateToken failed: %v", err)
    }
}

// helper: create a minimal router for tests
func setupRouterForTests() *gin.Engine {
    r := gin.Default()
    r.POST("/log", postLog)
    return r
}

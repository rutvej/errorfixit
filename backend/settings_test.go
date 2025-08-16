//go:build integration
// +build integration

package main

import (
    "bytes"
    "encoding/json"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func TestSettingsEndpoints(t *testing.T) {
    // setup in-memory DB
    d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
    if err != nil { t.Fatalf("open db: %v", err) }
    db = d
    db.AutoMigrate(&User{}, &Settings{}, &ErrorLog{})

    // create test user
    u := User{Username: "t1"}
    _ = u.SetPassword("p")
    if err := db.Create(&u).Error; err != nil { t.Fatalf("create user: %v", err) }

    // create gin router with AuthMiddleware simulated by setting user_id in context
    gin.SetMode(gin.TestMode)
    r := gin.New()
    r.POST("/settings", func(c *gin.Context){ c.Set("user_id", u.ID); postSettings(c) })
    r.GET("/settings", func(c *gin.Context){ c.Set("user_id", u.ID); getSettings(c) })

    // POST settings
    vals := map[string]string{"prompt": "hi", "github_token": "gt"}
    b, _ := json.Marshal(vals)
    req := httptest.NewRequest("POST", "/settings", bytes.NewReader(b))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    if w.Code != 200 { t.Fatalf("post settings failed: %d", w.Code) }

    // GET settings
    req2 := httptest.NewRequest("GET", "/settings", nil)
    w2 := httptest.NewRecorder()
    r.ServeHTTP(w2, req2)
    if w2.Code != 200 { t.Fatalf("get settings failed: %d", w2.Code) }
}

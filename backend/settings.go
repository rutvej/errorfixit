package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// simple Settings model stored in DB as JSON blob (for brevity)
type Settings struct {
    ID        uint   `gorm:"primaryKey" json:"id"`
    UserID    uint   `json:"user_id" gorm:"index"`
    GitHubToken string `json:"github_token"`
    JiraToken   string `json:"jira_token"`
    SlackToken  string `json:"slack_token"`
    Prompt      string `json:"prompt"`
    GitHubRepo  string `json:"github_repo"`
}

func getSettings(c *gin.Context) {
    uidv, _ := c.Get("user_id")
    uid := uint(0)
    if v, ok := uidv.(uint); ok { uid = v }
    var s Settings
    if err := db.Where("user_id = ?", uid).First(&s).Error; err != nil {
        // return empty settings if not found
        c.JSON(http.StatusOK, Settings{UserID: uid})
        return
    }
    c.JSON(http.StatusOK, s)
}

func postSettings(c *gin.Context) {
    uidv, _ := c.Get("user_id")
    uid := uint(0)
    if v, ok := uidv.(uint); ok { uid = v }
    var s Settings
    if err := c.BindJSON(&s); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
        return
    }
    s.UserID = uid
    // upsert settings for user
    var existing Settings
    if err := db.Where("user_id = ?", uid).First(&existing).Error; err == nil {
        existing.GitHubToken = s.GitHubToken
        existing.JiraToken = s.JiraToken
        existing.SlackToken = s.SlackToken
        db.Save(&existing)
        c.JSON(http.StatusOK, existing)
        return
    }
    if err := db.Create(&s).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }
    c.JSON(http.StatusOK, s)
}

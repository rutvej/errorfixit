package main

import (
    "net/http"
    "os"
    "time"

    "golang.org/x/crypto/bcrypt"
    "github.com/golang-jwt/jwt/v4"
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

// reference gorm to avoid unused import when building per-file
var _ gorm.DB

var jwtSecret = []byte("dev-secret")

func init() {
    if s := os.Getenv("JWT_SECRET"); s != "" {
        jwtSecret = []byte(s)
    }
}

// User model persisted in DB
type User struct {
    ID       uint   `gorm:"primaryKey" json:"id"`
    Username string `gorm:"uniqueIndex" json:"username"`
    Password string `json:"-"`
    CreatedAt time.Time
}

// simple JWT claims
type Claims struct {
    UserID uint `json:"user_id"`
    jwt.RegisteredClaims
}

func generateToken(userID uint) (string, error) {
    claims := Claims{UserID: userID}
    claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(24 * time.Hour))
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        if auth == "" || len(auth) < 7 || auth[:7] != "Bearer " {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
            return
        }
        tokenStr := auth[7:]
        token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
            return jwtSecret, nil
        })
        if err != nil || !token.Valid {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            return
        }
        if claims, ok := token.Claims.(*Claims); ok {
            c.Set("user_id", claims.UserID)
        }
        c.Next()
    }
}

// register: create user with bcrypt password
func register(c *gin.Context) {
    var payload struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := c.BindJSON(&payload); err != nil || payload.Username == "" || payload.Password == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
        return
    }
    // ensure DB available
    if db == nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db not initialized"})
        return
    }
    var exists User
    if err := db.Where("username = ?", payload.Username).First(&exists).Error; err == nil {
        c.JSON(http.StatusConflict, gin.H{"error": "username exists"})
        return
    }
    hash, _ := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
    u := User{Username: payload.Username, Password: string(hash)}
    if err := db.Create(&u).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }
    token, _ := generateToken(u.ID)
    c.JSON(http.StatusOK, gin.H{"token": token})
}

// login: validate username/password and return token
func login(c *gin.Context) {
    var payload struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := c.BindJSON(&payload); err != nil || payload.Username == "" || payload.Password == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
        return
    }
    var u User
    if err := db.Where("username = ?", payload.Username).First(&u).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
    if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(payload.Password)); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
    token, _ := generateToken(u.ID)
    c.JSON(http.StatusOK, gin.H{"token": token})
}

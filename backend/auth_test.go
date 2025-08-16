package main

import "testing"

// lightweight test that doesn't require DB driver — just verifies password hashing and token generation
func TestPasswordHashAndToken(t *testing.T) {
    u := User{Username: "bob"}
    if err := u.SetPassword("secret"); err != nil {
        t.Fatalf("set password: %v", err)
    }
    // Ensure password check passes
    if !u.CheckPassword("secret") {
        t.Fatalf("password check failed")
    }
    // token generation should produce a non-empty string (uses JWT)
    tok, err := generateToken(123)
    if err != nil || tok == "" {
        t.Fatalf("generate token failed: %v", err)
    }
}

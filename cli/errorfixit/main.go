package main

import (
    "fmt"
    "os"
    "encoding/json"
    "net/http"
    "bytes"
)

func usage() {
    fmt.Println("errorfixit push <api_url> <message> <stack> | push-file <api_url> <file>")
    fmt.Println("errorfixit delete <api_url> <id> <token>")
    fmt.Println("errorfixit login <api_url> <username> <password>")
}

func main() {
    if len(os.Args) < 2 {
        usage()
        os.Exit(1)
    }
    cmd := os.Args[1]
    switch cmd {
    case "push":
        if len(os.Args) < 5 {
            usage(); os.Exit(1)
        }
        api := os.Args[2]
        msg := os.Args[3]
        stack := os.Args[4]
        payload := map[string]string{"message": msg, "stacktrace": stack}
        b, _ := json.Marshal(payload)
        resp, err := http.Post(api+"/log", "application/json", bytes.NewReader(b))
        if err != nil { fmt.Println("error:", err); os.Exit(1) }
        defer resp.Body.Close()
        fmt.Println("pushed, status:", resp.Status)
    case "push-file":
        if len(os.Args) < 4 { usage(); os.Exit(1) }
        api := os.Args[2]
        fn := os.Args[3]
        data, err := os.ReadFile(fn)
        if err != nil { fmt.Println("read error:", err); os.Exit(1) }
        resp, err := http.Post(api+"/log", "application/json", bytes.NewReader(data))
        if err != nil { fmt.Println("error:", err); os.Exit(1) }
        defer resp.Body.Close()
        fmt.Println("pushed, status:", resp.Status)
    case "login":
        if len(os.Args) < 5 { usage(); os.Exit(1) }
        api := os.Args[2]
        user := os.Args[3]
        pass := os.Args[4]
        payload := map[string]string{"username": user, "password": pass}
        b, _ := json.Marshal(payload)
        resp, err := http.Post(api+"/auth/login", "application/json", bytes.NewReader(b))
        if err != nil { fmt.Println("error:", err); os.Exit(1) }
        defer resp.Body.Close()
        var out map[string]interface{}
        _ = json.NewDecoder(resp.Body).Decode(&out)
        if t, ok := out["token"].(string); ok { fmt.Println("token:", t); os.Exit(0) }
        fmt.Println("login failed")
    case "delete":
        if len(os.Args) < 5 {
            usage(); os.Exit(1)
        }
        api := os.Args[2]
        id := os.Args[3]
        token := os.Args[4]
        client := &http.Client{}
        req, _ := http.NewRequest("DELETE", api+"/logs/"+id, nil)
        req.Header.Set("Authorization", "Bearer "+token)
        resp, err := client.Do(req)
        if err != nil { fmt.Println("error:", err); os.Exit(1) }
        defer resp.Body.Close()
        fmt.Println("deleted, status:", resp.Status)
    default:
        usage(); os.Exit(1)
    }
}

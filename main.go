package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"

	_ "github.com/go-sql-driver/mysql"
)

// VULNERABILITY: Hardcoded credentials
const (
	DB_HOST     = "localhost"
	DB_USER     = "admin"
	DB_PASSWORD = "Admin123!"
	DB_NAME     = "webapp"
	API_KEY     = "sk-1234567890abcdef"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

var db *sql.DB

func main() {
	// Initialize database connection
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", DB_USER, DB_PASSWORD, DB_HOST, DB_NAME)
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	// Routes
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/search", searchHandler)
	http.HandleFunc("/profile", profileHandler)
	http.HandleFunc("/user/", userHandler)
	http.HandleFunc("/execute", executeHandler)
	http.HandleFunc("/fetch", fetchHandler)

	fmt.Println("Server starting on :8080")
	http.ListenAndServe(":8080", nil)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// VULNERABILITY: SQL Injection
func searchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	
	// VULNERABILITY: SQL injection via string concatenation
	sql := fmt.Sprintf("SELECT * FROM products WHERE name LIKE '%%%s%%'", query)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"query": sql})
}

// VULNERABILITY: XSS
func profileHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	
	// VULNERABILITY: No HTML encoding - XSS
	fmt.Fprintf(w, "<h1>Welcome, %s!</h1>", username)
}

// VULNERABILITY: IDOR
func userHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Path[6:] // Extract ID from /user/{id}
	
	// VULNERABILITY: No authorization check
	user := User{
		ID:       1,
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// VULNERABILITY: Command Injection
func executeHandler(w http.ResponseWriter, r *http.Request) {
	cmd := r.URL.Query().Get("cmd")
	
	// VULNERABILITY: Command injection
	output, err := exec.Command("sh", "-c", cmd).Output()
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "text/plain")
	w.Write(output)
}

// VULNERABILITY: SSRF
func fetchHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	
	// VULNERABILITY: SSRF - no URL validation
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	
	body, _ := ioutil.ReadAll(resp.Body)
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
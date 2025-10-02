package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/glebarez/sqlite"
	"github.com/rs/cors"
)

type Task struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	IsDone bool   `json:"isDone"`
}

func dbPath() string {
	// Allow overriding via env var
	if custom := os.Getenv("TODO_DB_PATH"); custom != "" {
		return custom
	}
	// Save DB in current working directory
	if cwd, err := os.Getwd(); err == nil {
		return filepath.Join(cwd, "tasks.db")
	}
	// Fallbacks
	if la := os.Getenv("LocalAppData"); la != "" {
		return filepath.Join(la, "GoReactTodo", "tasks.db")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".go-react-todo", "tasks.db")
}

func openDB() (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_busy_timeout=5000&_foreign_keys=on", dbPath())
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	// Ensure schema exists
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			is_done INTEGER NOT NULL DEFAULT 0
		);
	`); err != nil {
		return nil, err
	}
	return db, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func getTasks(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	rows, err := db.Query("SELECT id, name, is_done FROM tasks ORDER BY id DESC")
	if err != nil {
		log.Println("getTasks query error:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var isDoneInt int
		if err := rows.Scan(&t.ID, &t.Name, &isDoneInt); err != nil {
			log.Println("getTasks scan error:", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		t.IsDone = isDoneInt == 1
		tasks = append(tasks, t)
	}
	writeJSON(w, http.StatusOK, tasks)
}

func addTask(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	res, err := db.Exec("INSERT INTO tasks (name, is_done) VALUES (?, 0)", req.Name)
	if err != nil {
		log.Println("addTask insert error:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	id64, _ := res.LastInsertId()
	t := Task{ID: int(id64), Name: req.Name, IsDone: false}
	writeJSON(w, http.StatusCreated, t)
}

func toggleTask(w http.ResponseWriter, r *http.Request, db *sql.DB, id int) {
	// Flip the is_done bit and return the updated row
	_, err := db.Exec("UPDATE tasks SET is_done = CASE is_done WHEN 1 THEN 0 ELSE 1 END WHERE id = ?", id)
	if err != nil {
		log.Println("toggleTask update error:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	var t Task
	var isDoneInt int
	err = db.QueryRow("SELECT id, name, is_done FROM tasks WHERE id = ?", id).Scan(&t.ID, &t.Name, &isDoneInt)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	} else if err != nil {
		log.Println("toggleTask select error:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	t.IsDone = isDoneInt == 1
	writeJSON(w, http.StatusOK, t)
}

func deleteTask(w http.ResponseWriter, r *http.Request, db *sql.DB, id int) {
	_, err := db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		log.Println("deleteTask error:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	db, err := openDB()
	if err != nil {
		log.Fatal("openDB error:", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	// /tasks GET (list) and POST (create)
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getTasks(w, r, db)
			return
		}
		if r.Method == http.MethodPost {
			addTask(w, r, db)
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	// /tasks/{id} PUT (toggle) and DELETE
	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodPut:
			toggleTask(w, r, db, id)
		case http.MethodDelete:
			deleteTask(w, r, db, id)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	h := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: false,
	}).Handler(mux)

	fmt.Println("🚀 Go API running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", h))
}

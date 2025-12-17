package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

type Todo struct {
	ID   int    `json:"id"`
	Task string `json:"task"`
}

func TodoHandler(db *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method == http.MethodGet {
			// Check cache
			val, err := rdb.Get(ctx, "todos").Result()
			if err == nil {
				w.Write([]byte(val))
				return
			}

			// Fetch from DB
			rows, err := db.Query("SELECT id, task FROM todos")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			var todos []Todo
			for rows.Next() {
				var t Todo
				rows.Scan(&t.ID, &t.Task)
				todos = append(todos, t)
			}

			if len(todos) == 0 {
				data, _ := json.Marshal([]Todo{})
				w.Write(data)
				return
			}

			data, _ := json.Marshal(todos)
			rdb.Set(ctx, "todos", data, 0)
			w.Write(data)
		}

		if r.Method == http.MethodPost {
			var t Todo
			json.NewDecoder(r.Body).Decode(&t)
			_, err := db.Exec("INSERT INTO todos(task) VALUES($1)", t.Task)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			// Delete cache
			rdb.Del(ctx, "todos")
			w.WriteHeader(http.StatusCreated)
		}
	}
}

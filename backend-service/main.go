package main

import (
	"log"
	"net/http"

	"backend-service/cache"
	"backend-service/db"
	"backend-service/handlers"
)

func main() {
	database := db.ConnectPostgres()
	redis := cache.ConnectRedis()

	http.HandleFunc("/todos", handlers.TodoHandler(database, redis))

	log.Println("Backend running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

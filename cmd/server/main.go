package main

import (
	"log"
	"net/http"
	"time"

	"tasks-api/internal/handlers"
	apphttp "tasks-api/internal/http"
	"tasks-api/internal/storage"
)

func main() {
	// In-memory реализация хранилища задач.
	var store storage.Storage = storage.New()

	h := handlers.New(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)         // GET
	mux.HandleFunc("/tasks", h.TasksCollection) // GET, POST
	mux.HandleFunc("/tasks/", h.TaskItem)       // GET, PUT, DELETE

	server := &http.Server{
		Addr:         ":8080",
		Handler:      apphttp.LoggingMiddleware(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Println("server listening on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

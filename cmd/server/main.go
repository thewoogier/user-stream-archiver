package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/user/user-stream-archiver/internal/store"
	"github.com/user/user-stream-archiver/internal/worker"
)

func main() {
	fmt.Println("Starting User Stream Archiver...")

	// Initialize store
	db := store.NewStore("archive.json")

	// Start background worker
	go worker.StartPoller(db)

	// API Endpoints
	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// TODO: This read might conflict with the worker writing
		stats := db.GetStats()
		json.NewEncoder(w).Encode(stats)
	})

	fmt.Println("Server running on port 8080")
	// TODO: Add graceful shutdown
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}

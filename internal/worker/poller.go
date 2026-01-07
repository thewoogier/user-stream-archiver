package worker

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/user/user-stream-archiver/internal/models"
	"github.com/user/user-stream-archiver/internal/store"
)

// TODO: Make this configurable
const API_URL = "https://randomuser.me/api/?results=5"
const POLL_INTERVAL = 20 * time.Second

func StartPoller(db *store.ArchiverStore) {
	ticker := time.NewTicker(POLL_INTERVAL)
	
	// Run immediately once
	fetchAndSave(db)

	for range ticker.C {
		fetchAndSave(db)
	}
}

func fetchAndSave(db *store.ArchiverStore) {
	fmt.Println("Fetching new users...")
	resp, err := http.Get(API_URL)
	if err != nil {
		// TODO: Implement better error logging
		fmt.Printf("Error fetching data: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result models.RandomUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Printf("Error decoding response: %v\n", err)
		return
	}

	if err := db.SaveUsers(result.Results); err != nil {
		fmt.Printf("Error saving to archive: %v\n", err)
	} else {
		fmt.Printf("Successfully archived %d users\n", len(result.Results))
	}
}

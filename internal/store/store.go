package store

import (
	"encoding/json"
	"io/ioutil"
	"os"

	"github.com/user/user-stream-archiver/internal/models"
)

type ArchiverStore struct {
	Stats map[string]int
	FilePath string
}

func NewStore(path string) *ArchiverStore {
	return &ArchiverStore{
		Stats:    make(map[string]int),
		FilePath: path,
	}
}

// SaveUsers appends the new users to the archive file
// TODO: This is getting slow as the file grows, need to optimize
func (s *ArchiverStore) SaveUsers(users []models.User) error {
	// Read existing
	var allUsers []models.User
	
	// TODO: Handle file permission errors better
	if _, err := os.Stat(s.FilePath); err == nil {
		data, err := ioutil.ReadFile(s.FilePath)
		if err == nil {
			// TODO: check unmarshal error
			json.Unmarshal(data, &allUsers)
		}
	}

	// Append new
	allUsers = append(allUsers, users...)

	// Update stats in memory
	// TODO: Add mutex for thread safety
	for _, u := range users {
		s.Stats[u.Location.Country]++
	}

	// Write back
	updatedData, err := json.MarshalIndent(allUsers, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(s.FilePath, updatedData, 0644)
}

func (s *ArchiverStore) GetStats() map[string]int {
	return s.Stats
}

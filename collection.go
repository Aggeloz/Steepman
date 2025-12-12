// Package main provides collection management for Steepman.
// Collections allow users to organize and save HTTP requests for later use,
// similar to Postman's collection feature.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SavedRequest represents a single HTTP request saved within a collection.
// All fields are serialized to/from JSON for persistent storage.
type SavedRequest struct {
	Name    string     `json:"name"`    // User-friendly name for the request
	Method  httpMethod `json:"method"`  // HTTP method (GET, POST, etc.)
	URL     string     `json:"url"`     // Target URL
	Headers string     `json:"headers"` // Headers in "Key: Value" format
	Body    string     `json:"body"`    // Request body content
}

// Collection represents a group of related HTTP requests.
// Collections are stored as JSON files in ~/.steepman/collections/
type Collection struct {
	Name     string         `json:"name"`     // Collection name (also used as filename)
	Requests []SavedRequest `json:"requests"` // List of saved requests in this collection
}

// CollectionManager handles loading, saving, and managing collections.
// It maintains the in-memory state and synchronizes with filesystem storage.
type CollectionManager struct {
	Collections    []Collection // All loaded collections
	collectionsDir string       // Path to collections directory (~/.steepman/collections/)
}

// NewCollectionManager creates a new collection manager and loads existing collections.
// It ensures the collections directory exists and loads all .json files from it.
//
// The collections directory is created at: ~/.steepman/collections/
//
// Returns an error if:
//   - The home directory cannot be determined
//   - The collections directory cannot be created
//   - Collections cannot be loaded from disk
func NewCollectionManager() (*CollectionManager, error) {
	// Get user's home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// Construct path to collections directory
	collectionsDir := filepath.Join(homeDir, ".steepman", "collections")

	// Create directory structure if it doesn't exist
	if err := os.MkdirAll(collectionsDir, 0755); err != nil {
		return nil, err
	}

	cm := &CollectionManager{
		Collections:    make([]Collection, 0),
		collectionsDir: collectionsDir,
	}

	// Load existing collections from disk
	if err := cm.LoadCollections(); err != nil {
		return nil, err
	}

	return cm, nil
}

// LoadCollections reads all collection JSON files from the collections directory
// and loads them into memory. Existing collections in memory are replaced.
//
// Files that fail to parse are silently skipped to prevent corruption from
// breaking the entire application.
func (cm *CollectionManager) LoadCollections() error {
	files, err := os.ReadDir(cm.collectionsDir)
	if err != nil {
		return err
	}

	// Start with empty collections list
	cm.Collections = make([]Collection, 0)

	// Read each .json file in the directory
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".json" {
			data, err := os.ReadFile(filepath.Join(cm.collectionsDir, file.Name()))
			if err != nil {
				continue // Skip files that can't be read
			}

			var collection Collection
			if err := json.Unmarshal(data, &collection); err != nil {
				continue // Skip files that can't be parsed
			}

			cm.Collections = append(cm.Collections, collection)
		}
	}

	return nil
}

// SaveCollection writes a collection to disk as a JSON file.
// The file is named after the collection (e.g., "MyCollection.json").
// Existing files with the same name are overwritten.
//
// The JSON is formatted with indentation for human readability.
func (cm *CollectionManager) SaveCollection(collection Collection) error {
	// Marshal collection to pretty-printed JSON
	data, err := json.MarshalIndent(collection, "", "  ")
	if err != nil {
		return err
	}

	// Write to file named after the collection
	filename := filepath.Join(cm.collectionsDir, fmt.Sprintf("%s.json", collection.Name))
	return os.WriteFile(filename, data, 0644)
}

// CreateCollection creates a new empty collection with the given name.
// The collection is immediately saved to disk and added to the in-memory list.
//
// Returns an error if a collection with the same name already exists.
func (cm *CollectionManager) CreateCollection(name string) error {
	// Check for duplicate collection names
	for _, c := range cm.Collections {
		if c.Name == name {
			return fmt.Errorf("collection '%s' already exists", name)
		}
	}

	// Create new collection with empty requests list
	collection := Collection{
		Name:     name,
		Requests: make([]SavedRequest, 0),
	}

	// Save to disk
	if err := cm.SaveCollection(collection); err != nil {
		return err
	}

	// Add to in-memory list
	cm.Collections = append(cm.Collections, collection)
	return nil
}

// AddRequestToCollection adds a new request to an existing collection.
// The updated collection is immediately saved to disk.
//
// Returns an error if the collection doesn't exist.
func (cm *CollectionManager) AddRequestToCollection(collectionName string, request SavedRequest) error {
	// Find the collection and add the request
	for i, collection := range cm.Collections {
		if collection.Name == collectionName {
			cm.Collections[i].Requests = append(cm.Collections[i].Requests, request)
			return cm.SaveCollection(cm.Collections[i])
		}
	}
	return fmt.Errorf("collection '%s' not found", collectionName)
}

// DeleteCollection removes a collection from memory and deletes its file from disk.
//
// Returns an error if:
//   - The collection doesn't exist
//   - The file cannot be deleted
func (cm *CollectionManager) DeleteCollection(name string) error {
	for i, c := range cm.Collections {
		if c.Name == name {
			// Remove from in-memory list
			cm.Collections = append(cm.Collections[:i], cm.Collections[i+1:]...)

			// Delete the JSON file
			filename := filepath.Join(cm.collectionsDir, fmt.Sprintf("%s.json", name))
			return os.Remove(filename)
		}
	}
	return fmt.Errorf("collection '%s' not found", name)
}

// DeleteRequestFromCollection removes a specific request from a collection by index.
// The updated collection is immediately saved to disk.
//
// Returns an error if:
//   - The collection doesn't exist
//   - The request index is out of bounds
func (cm *CollectionManager) DeleteRequestFromCollection(collectionName string, requestIndex int) error {
	for i, collection := range cm.Collections {
		if collection.Name == collectionName {
			// Validate request index
			if requestIndex < 0 || requestIndex >= len(collection.Requests) {
				return fmt.Errorf("invalid request index")
			}

			// Remove request from slice using slice tricks
			cm.Collections[i].Requests = append(
				cm.Collections[i].Requests[:requestIndex],
				cm.Collections[i].Requests[requestIndex+1:]...,
			)

			// Save updated collection to disk
			return cm.SaveCollection(cm.Collections[i])
		}
	}
	return fmt.Errorf("collection '%s' not found", collectionName)
}

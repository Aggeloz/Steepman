package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type SavedRequest struct {
	Name    string     `json:"name"`
	Method  httpMethod `json:"method"`
	URL     string     `json:"url"`
	Headers string     `json:"headers"`
	Body    string     `json:"body"`
}

type Collection struct {
	Name     string          `json:"name"`
	Requests []SavedRequest  `json:"requests"`
}

type CollectionManager struct {
	Collections  []Collection
	collectionsDir string
}

func NewCollectionManager() (*CollectionManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	collectionsDir := filepath.Join(homeDir, ".steepman", "collections")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(collectionsDir, 0755); err != nil {
		return nil, err
	}

	cm := &CollectionManager{
		Collections:  make([]Collection, 0),
		collectionsDir: collectionsDir,
	}

	// Load existing collections
	if err := cm.LoadCollections(); err != nil {
		return nil, err
	}

	return cm, nil
}

func (cm *CollectionManager) LoadCollections() error {
	files, err := os.ReadDir(cm.collectionsDir)
	if err != nil {
		return err
	}

	cm.Collections = make([]Collection, 0)

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".json" {
			data, err := os.ReadFile(filepath.Join(cm.collectionsDir, file.Name()))
			if err != nil {
				continue
			}

			var collection Collection
			if err := json.Unmarshal(data, &collection); err != nil {
				continue
			}

			cm.Collections = append(cm.Collections, collection)
		}
	}

	return nil
}

func (cm *CollectionManager) SaveCollection(collection Collection) error {
	data, err := json.MarshalIndent(collection, "", "  ")
	if err != nil {
		return err
	}

	filename := filepath.Join(cm.collectionsDir, fmt.Sprintf("%s.json", collection.Name))
	return os.WriteFile(filename, data, 0644)
}

func (cm *CollectionManager) CreateCollection(name string) error {
	// Check if collection already exists
	for _, c := range cm.Collections {
		if c.Name == name {
			return fmt.Errorf("collection '%s' already exists", name)
		}
	}

	collection := Collection{
		Name:     name,
		Requests: make([]SavedRequest, 0),
	}

	if err := cm.SaveCollection(collection); err != nil {
		return err
	}

	cm.Collections = append(cm.Collections, collection)
	return nil
}

func (cm *CollectionManager) AddRequestToCollection(collectionName string, request SavedRequest) error {
	for i, collection := range cm.Collections {
		if collection.Name == collectionName {
			cm.Collections[i].Requests = append(cm.Collections[i].Requests, request)
			return cm.SaveCollection(cm.Collections[i])
		}
	}
	return fmt.Errorf("collection '%s' not found", collectionName)
}

func (cm *CollectionManager) DeleteCollection(name string) error {
	for i, c := range cm.Collections {
		if c.Name == name {
			// Remove from slice
			cm.Collections = append(cm.Collections[:i], cm.Collections[i+1:]...)

			// Delete file
			filename := filepath.Join(cm.collectionsDir, fmt.Sprintf("%s.json", name))
			return os.Remove(filename)
		}
	}
	return fmt.Errorf("collection '%s' not found", name)
}

func (cm *CollectionManager) DeleteRequestFromCollection(collectionName string, requestIndex int) error {
	for i, collection := range cm.Collections {
		if collection.Name == collectionName {
			if requestIndex < 0 || requestIndex >= len(collection.Requests) {
				return fmt.Errorf("invalid request index")
			}

			// Remove request from slice
			cm.Collections[i].Requests = append(
				cm.Collections[i].Requests[:requestIndex],
				cm.Collections[i].Requests[requestIndex+1:]...,
			)

			return cm.SaveCollection(cm.Collections[i])
		}
	}
	return fmt.Errorf("collection '%s' not found", collectionName)
}

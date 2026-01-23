package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Bookmark stores the reading progress for a file
type Bookmark struct {
	LastLine int `json:"lastLine"`
}

// BookmarkStore maps absolute file paths to their bookmarks
type BookmarkStore map[string]Bookmark

// getBookmarkPath returns the path to the bookmarks.json file
// It respects XDG_CONFIG_HOME with fallback to $HOME/.config
func getBookmarkPath() (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %w", err)
		}
		configDir = filepath.Join(home, ".config")
	}

	srConfigDir := filepath.Join(configDir, "sr")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(srConfigDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(srConfigDir, "bookmarks.json"), nil
}

// LoadBookmarks reads the bookmarks from disk
// Returns an empty BookmarkStore if the file doesn't exist (first run)
func LoadBookmarks() (BookmarkStore, error) {
	bookmarkPath, err := getBookmarkPath()
	if err != nil {
		return make(BookmarkStore), err
	}

	data, err := os.ReadFile(bookmarkPath)
	if err != nil {
		// If file doesn't exist, return empty store (not an error)
		if os.IsNotExist(err) {
			return make(BookmarkStore), nil
		}
		return make(BookmarkStore), fmt.Errorf("failed to read bookmarks file: %w", err)
	}

	var store BookmarkStore
	if err := json.Unmarshal(data, &store); err != nil {
		return make(BookmarkStore), fmt.Errorf("failed to parse bookmarks JSON: %w", err)
	}

	return store, nil
}

// SaveBookmarks writes the bookmarks to disk
func SaveBookmarks(store BookmarkStore) error {
	bookmarkPath, err := getBookmarkPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal bookmarks: %w", err)
	}

	if err := os.WriteFile(bookmarkPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write bookmarks file: %w", err)
	}

	return nil
}

// GetBookmark retrieves the bookmark for a given file path
// Returns (lineNumber, true) if bookmark exists, (0, false) otherwise
func GetBookmark(store BookmarkStore, filePath string) (int, bool) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return 0, false
	}

	bookmark, exists := store[absPath]
	if !exists {
		return 0, false
	}

	return bookmark.LastLine, true
}

// UpdateBookmark updates or creates a bookmark for the given file
func UpdateBookmark(store BookmarkStore, filePath string, lineNumber int) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	store[absPath] = Bookmark{
		LastLine: lineNumber,
	}

	return nil
}

// DeleteBookmark removes a bookmark for the given file
func DeleteBookmark(store BookmarkStore, filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	delete(store, absPath)
	return nil
}

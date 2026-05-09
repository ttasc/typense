// This file handles the loading and management of game dictionaries.
// It supports reading from embedded files or from a custom file path provided by the user.
package main

import (
	"embed"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

//go:embed dicts/*
var embeddedDicts embed.FS

// WordManager holds the active dictionary and provides random words for spawning enemies.
type WordManager struct {
	Words[]string
}

// ListEmbeddedThemes prints all available dictionary files bundled within the binary.
func ListEmbeddedThemes() error {
	entries, err := embeddedDicts.ReadDir("dicts")
	if err != nil {
		return fmt.Errorf("failed to read embedded dictionaries: %w", err)
	}

	fmt.Println("Available embedded themes:")
	for _, entry := range entries {
		fmt.Printf("  - %s\n", entry.Name())
	}
	return nil
}

// LoadWordManager initializes a WordManager by loading words from a file.
// If customPath is provided, it reads from the local filesystem.
// Otherwise, it attempts to load from the embedded dicts directory using the theme name.
func LoadWordManager(theme string, customPath string) (*WordManager, error) {
	var data[]byte
	var err error

	if customPath != "" {
		// Load from user's local filesystem
		data, err = os.ReadFile(customPath)
		if err != nil {
			return nil, fmt.Errorf("could not read custom dictionary '%s': %w", customPath, err)
		}
	} else {
		// Load from embedded filesystem
		embeddedPath := fmt.Sprintf("dicts/%s", theme)
		data, err = embeddedDicts.ReadFile(embeddedPath)
		if err != nil {
			return nil, fmt.Errorf("could not load embedded theme '%s': %w", theme, err)
		}
	}

	return parseDictData(data)
}

// parseDictData cleans the raw file bytes, splits them into a slice, and removes invalid entries.
func parseDictData(data[]byte) (*WordManager, error) {
	rawText := string(data)
	lines := strings.Split(rawText, "\n")

	var validWords[]string
	for _, line := range lines {
		// Clean the string: remove carriage returns, spaces, and convert to lowercase.
		cleaned := strings.TrimSpace(line)
		cleaned = strings.ToLower(cleaned)

		// Only accept words without spaces and longer than 1 character
		if len(cleaned) > 1 && !strings.Contains(cleaned, " ") {
			validWords = append(validWords, cleaned)
		}
	}

	if len(validWords) == 0 {
		return nil, fmt.Errorf("dictionary is empty or contains no valid words")
	}

	return &WordManager{Words: validWords}, nil
}

// GetRandomWord returns a random string from the loaded dictionary.
func (wm *WordManager) GetRandomWord() string {
	idx := rand.Intn(len(wm.Words))
	return wm.Words[idx]
}

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type listing struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

type store struct {
	NextID   int       `json:"next_id"`
	Listings []listing `json:"listings"`
}

// storePath is ~/.config/deals/listings.json on Linux, with the
// equivalent per-user config folder on macOS and Windows.
func storePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "deals", "listings.json"), nil
}

func loadStore() (*store, error) {
	path, err := storePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &store{NextID: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	var s store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("corrupt file %s: %w", path, err)
	}
	if s.NextID < 1 {
		s.NextID = 1
	}
	return &s, nil
}

func (s *store) write() error {
	path, err := storePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	// Write to a temp file, then rename, so a crash can't leave a half-written file.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func saveListing(content string) (listing, error) {
	s, err := loadStore()
	if err != nil {
		return listing{}, err
	}
	l := listing{ID: s.NextID, Content: content}
	s.NextID++
	s.Listings = append(s.Listings, l)
	return l, s.write()
}

func findListing(id int) (listing, error) {
	s, err := loadStore()
	if err != nil {
		return listing{}, err
	}
	for _, l := range s.Listings {
		if l.ID == id {
			return l, nil
		}
	}
	return listing{}, fmt.Errorf("no saved listing #%d", id)
}

func listListings() ([]listing, error) {
	s, err := loadStore()
	if err != nil {
		return nil, err
	}
	return s.Listings, nil
}

func deleteListing(id int) error {
	s, err := loadStore()
	if err != nil {
		return err
	}
	for i, l := range s.Listings {
		if l.ID == id {
			s.Listings = slices.Delete(s.Listings, i, i+1)
			return s.write()
		}
	}
	return fmt.Errorf("no saved listing #%d", id)
}

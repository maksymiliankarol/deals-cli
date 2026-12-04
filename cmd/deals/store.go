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

// dataPath is ~/.config/deals/<name> on Linux, with the equivalent
// per-user config folder on macOS.
func dataPath(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "deals", name), nil
}

// readJSON loads a data file into v. A missing file is fine: v stays untouched.
func readJSON(name string, v any) error {
	path, err := dataPath(name)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("corrupt file %s: %w", path, err)
	}
	return nil
}

// writeJSON saves v so that only your user can read it. It writes a temp file
// first and renames it, so a crash can't leave a half-written file.
func writeJSON(name string, v any) error {
	path, err := dataPath(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func loadStore() (*store, error) {
	s := &store{NextID: 1}
	if err := readJSON("listings.json", s); err != nil {
		return nil, err
	}
	if s.NextID < 1 {
		s.NextID = 1
	}
	return s, nil
}

func (s *store) write() error {
	return writeJSON("listings.json", s)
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

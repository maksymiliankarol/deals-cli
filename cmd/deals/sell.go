package main

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type match struct {
	ID        int     `json:"id"`
	Content   string  `json:"content"`
	CreatedAt string  `json:"created_at"`
	Score     float64 `json:"score"`
	BudgetMin int     `json:"budget_min"`
	BudgetMax int     `json:"budget_max"`
}

func runSell(args []string) error {
	// No arguments, or flags first: a one-off search.
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return sellSearch(args)
	}

	switch args[0] {
	case "add":
		return sellAdd(args[1:])
	case "list":
		return sellList()
	case "delete":
		return sellDelete(args[1:])
	default:
		return sellByID(args)
	}
}

func sellSearch(args []string) error {
	query, err := parseContent("sell", args)
	if err != nil {
		return err
	}
	return search(query)
}

func sellAdd(args []string) error {
	text, err := parseContent("sell add", args)
	if err != nil {
		return err
	}
	l, err := saveListing(text)
	if err != nil {
		return err
	}
	fmt.Printf("Saved as #%d\n", l.ID)
	return nil
}

func sellByID(args []string) error {
	id, err := parseID(args[0])
	if err != nil {
		return fmt.Errorf("unknown sell command %q (see: deals help)", args[0])
	}
	if len(args) != 1 {
		return errors.New("usage: deals sell ID")
	}
	l, err := findListing(id)
	if err != nil {
		return err
	}
	fmt.Printf("Using saved listing #%d: %s\n\n", l.ID, clean(l.Content))
	return search(l.Content)
}

func sellList() error {
	listings, err := listListings()
	if err != nil {
		return err
	}
	if len(listings) == 0 {
		fmt.Println("No saved listings. Save one with: deals sell add --content TEXT")
		return nil
	}
	for _, l := range listings {
		fmt.Printf("#%d  %s\n", l.ID, clean(l.Content))
	}
	return nil
}

func sellDelete(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: deals sell delete ID")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}
	if err := deleteListing(id); err != nil {
		return err
	}
	fmt.Printf("Deleted #%d\n", id)
	return nil
}

// search sends the query to the API and prints the matches.
func search(query string) error {
	var matches []match
	if err := post("/sell", map[string]string{"content": query}, &matches); err != nil {
		return err
	}
	if len(matches) == 0 {
		fmt.Println("No matches found.")
		return nil
	}
	for _, m := range matches {
		fmt.Printf("#%d  score %.2f  %s  budget $%d-%d\n    %s\n", m.ID, m.Score, m.CreatedAt, m.BudgetMin, m.BudgetMax, clean(m.Content))
	}
	return nil
}

// parseContent parses a single --content flag and returns the trimmed text.
func parseContent(name string, args []string) (string, error) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	content := fs.String("content", "", "what you are selling (required)")
	fs.Parse(args)

	if fs.NArg() > 0 {
		return "", fmt.Errorf("unexpected argument %q (put the --content text in quotes)", fs.Arg(0))
	}
	text := strings.TrimSpace(*content)
	if text == "" {
		return "", errors.New("--content is required (see: deals help)")
	}
	return text, nil
}

func parseID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("invalid ID %q", s)
	}
	return id, nil
}

// clean replaces control characters so listings written by other users
// can't inject terminal escape sequences into your screen.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

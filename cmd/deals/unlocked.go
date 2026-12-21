package main

import "slices"

// pendingUnlock is a checkout this machine started but hasn't finished.
type pendingUnlock struct {
	SessionID   string `json:"session_id"`
	CheckoutURL string `json:"checkout_url"`
	CreatedAt   int64  `json:"created_at"` // unix seconds
}

// unlockedListing is a buy listing with its contact details, as returned
// by the API. ID is the server's listing ID, the same one sell results show.
type unlockedListing struct {
	ID        int    `json:"id"`
	Content   string `json:"content"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	BudgetMin int    `json:"budget_min"`
	BudgetMax int    `json:"budget_max"`
	CreatedAt string `json:"created_at"`
}

const pendingFile = "pending.json"
const unlockedFile = "unlocked.json"

// loadPending returns pending checkouts keyed by listing ID.
func loadPending() (map[int]pendingUnlock, error) {
	p := map[int]pendingUnlock{}
	err := readJSON(pendingFile, &p)
	return p, err
}

func savePending(id int, p pendingUnlock) error {
	all, err := loadPending()
	if err != nil {
		return err
	}
	all[id] = p
	return writeJSON(pendingFile, all)
}

func removePending(id int) error {
	all, err := loadPending()
	if err != nil {
		return err
	}
	delete(all, id)
	return writeJSON(pendingFile, all)
}

func loadUnlocked() ([]unlockedListing, error) {
	var items []unlockedListing
	err := readJSON(unlockedFile, &items)
	return items, err
}

// findUnlocked returns the index of the listing with this ID, or -1.
func findUnlocked(items []unlockedListing, id int) int {
	return slices.IndexFunc(items, func(l unlockedListing) bool { return l.ID == id })
}

func saveUnlocked(l unlockedListing) error {
	items, err := loadUnlocked()
	if err != nil {
		return err
	}
	if i := findUnlocked(items, l.ID); i >= 0 {
		items[i] = l
	} else {
		items = append(items, l)
	}
	return writeJSON(unlockedFile, items)
}

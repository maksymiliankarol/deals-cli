package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Must match the checkout expiry set by the API (35 minutes).
const checkoutLifetime = 35 * time.Minute

func runUnlock(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: deals unlock ID")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	// Already unlocked on this machine: nothing to pay for.
	items, err := loadUnlocked()
	if err != nil {
		return err
	}
	if i := findUnlocked(items, id); i >= 0 {
		fmt.Println("Already unlocked:")
		printUnlocked(items[i])
		return nil
	}

	// A payment started earlier? Check it first, so nobody pays twice.
	pending, err := loadPending()
	if err != nil {
		return err
	}
	p, resuming := pending[id]
	if resuming {
		l, paid, err := checkPaid(id, p.SessionID)
		if err != nil {
			return err
		}
		if paid {
			return finishUnlock(id, l)
		}
		if time.Since(time.Unix(p.CreatedAt, 0)) > checkoutLifetime {
			resuming = false // expired without payment: start over
		}
	}
	if !resuming {
		p, err = startCheckout(id)
		if err != nil {
			return err
		}
	}

	fmt.Printf("To unlock listing #%d, pay here:\n\n  %s\n\n", id, clean(p.CheckoutURL))
	fmt.Println("Waiting for payment... (Ctrl-C to stop; run the same command to resume)")

	l, err := waitForPayment(id, p.SessionID)
	if err != nil {
		return err
	}
	return finishUnlock(id, l)
}

// startCheckout asks the API for a payment link and remembers it on disk.
func startCheckout(id int) (pendingUnlock, error) {
	status, data, err := send("/unlock", map[string]int{"id": id})
	if err != nil {
		return pendingUnlock{}, err
	}
	if status != http.StatusPaymentRequired {
		return pendingUnlock{}, statusError(status)
	}

	var res struct {
		CheckoutURL string `json:"checkout_url"`
		SessionID   string `json:"session_id"`
	}
	if err := json.Unmarshal(data, &res); err != nil ||
		!validCheckoutURL(res.CheckoutURL) || !strings.HasPrefix(res.SessionID, "cs_") {
		return pendingUnlock{}, errors.New("unexpected response from server")
	}

	p := pendingUnlock{SessionID: res.SessionID, CheckoutURL: res.CheckoutURL, CreatedAt: time.Now().Unix()}
	return p, savePending(id, p)
}

// validCheckoutURL only accepts Stripe's hosted checkout. The URL comes from
// a server we don't control, and the user is about to pay on it.
func validCheckoutURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host == "checkout.stripe.com"
}

var errGone = errors.New("this listing is no longer available; if you paid, you will be refunded")

// checkPaid asks the API whether the session has been paid. It returns the
// listing when it has, and false while the payment is still pending.
func checkPaid(id int, sessionID string) (unlockedListing, bool, error) {
	status, data, err := send("/unlock", map[string]any{"id": id, "session_id": sessionID})
	if err != nil {
		return unlockedListing{}, false, err
	}

	switch status {
	case http.StatusAccepted:
		return unlockedListing{}, false, nil
	case http.StatusOK:
		var l unlockedListing
		if err := json.Unmarshal(data, &l); err != nil || l.ID != id {
			return unlockedListing{}, false, errors.New("unexpected response from server")
		}
		return l, true, nil
	case http.StatusGone:
		if err := removePending(id); err != nil {
			return unlockedListing{}, false, err
		}
		return unlockedListing{}, false, errGone
	default:
		return unlockedListing{}, false, statusError(status)
	}
}

// waitForPayment polls with a growing delay (2s up to 10s) for up to 10 minutes.
func waitForPayment(id int, sessionID string) (unlockedListing, error) {
	deadline := time.Now().Add(10 * time.Minute)
	delay := 2 * time.Second

	for {
		time.Sleep(delay)

		l, paid, err := checkPaid(id, sessionID)
		if errors.Is(err, errGone) {
			return unlockedListing{}, err // sold to someone else: resuming won't help
		}
		if err != nil {
			return unlockedListing{}, fmt.Errorf("%w (run deals unlock %d again to resume)", err, id)
		}
		if paid {
			return l, nil
		}
		if time.Now().After(deadline) {
			return unlockedListing{}, fmt.Errorf("still waiting for payment; run deals unlock %d again to resume", id)
		}
		delay = min(delay*3/2, 10*time.Second)
	}
}

func finishUnlock(id int, l unlockedListing) error {
	if err := saveUnlocked(l); err != nil {
		return err
	}
	if err := removePending(id); err != nil {
		return err
	}
	fmt.Println("Unlocked and saved:")
	printUnlocked(l)
	return nil
}

func runUnlocked(args []string) error {
	if len(args) != 1 || args[0] != "list" {
		return errors.New("usage: deals unlocked list")
	}
	items, err := loadUnlocked()
	if err != nil {
		return err
	}
	if len(items) == 0 {
		fmt.Println("Nothing unlocked yet. Unlock a listing with: deals unlock ID")
		return nil
	}
	for i, l := range items {
		if i > 0 {
			fmt.Println()
		}
		printUnlocked(l)
	}
	return nil
}

func printUnlocked(l unlockedListing) {
	fmt.Printf("#%d  %s\n    %s\n    budget: $%d-%d\n    email: %s\n    phone: %s\n",
		l.ID, clean(l.CreatedAt), clean(l.Content), l.BudgetMin, l.BudgetMax, clean(l.Email), clean(l.Phone))
}

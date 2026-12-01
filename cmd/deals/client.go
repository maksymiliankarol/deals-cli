package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Replace with your deployed Worker URL.
const defaultBaseURL = "https://deals-api.metalogrom.com"

var httpClient = &http.Client{Timeout: 15 * time.Second}

func baseURL() string {
	if u := os.Getenv("DEALS_API_URL"); u != "" {
		return u
	}
	return defaultBaseURL
}

func statusError(code int) error {
	switch {
	case code == http.StatusBadRequest:
		return errors.New("the server rejected your input; check that the email and phone number look valid")
	case code == http.StatusTooManyRequests:
		return errors.New("too many requests; wait a minute and try again")
	case code >= 500:
		return errors.New("the server had a problem; try again later")
	default:
		return fmt.Errorf("unexpected response from server (HTTP %d)", code)
	}
}

// post sends body as JSON to path and decodes the JSON response into out.
func post(path string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	resp, err := httpClient.Post(baseURL()+path, "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("could not reach the server: %w", err)
	}
	defer resp.Body.Close()

	// Never read more than 1 MiB from a server we don't control.
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return statusError(resp.StatusCode)
	}
	return json.Unmarshal(data, out)
}

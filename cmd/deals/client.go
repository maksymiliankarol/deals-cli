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

const defaultBaseURL = "https://deals-api.metalogrom.com"

var httpClient = &http.Client{Timeout: 15 * time.Second}

func baseURL() string {
	if u := os.Getenv("DEALS_API_URL"); u != "" {
		return u
	}
	return defaultBaseURL
}

// send POSTs body as JSON to path and returns the status code and raw body.
func send(path string, body any) (int, []byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}

	resp, err := httpClient.Post(baseURL()+path, "application/json", bytes.NewReader(payload))
	if err != nil {
		return 0, nil, fmt.Errorf("could not reach the server: %w", err)
	}
	defer resp.Body.Close()

	// Never read more than 1 MiB from a server we don't control.
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, data, nil
}

// post sends body and decodes a successful (2xx) JSON response into out.
func post(path string, body, out any) error {
	status, data, err := send(path, body)
	if err != nil {
		return err
	}
	if status >= 300 {
		return statusError(status)
	}
	return json.Unmarshal(data, out)
}

func statusError(code int) error {
	switch {
	case code == http.StatusBadRequest:
		return errors.New("the server rejected your input; check the email and phone, and keep contact details out of --content, and keep the budget max withing 5x the min")
	case code == http.StatusNotFound:
		return errors.New("not found: check the listing ID")
	case code == http.StatusTooManyRequests:
		return errors.New("too many requests; wait a minute and try again")
	case code >= 500:
		return errors.New("the server had a problem; try again later")
	default:
		return fmt.Errorf("unexpected response from server (HTTP %d)", code)
	}
}

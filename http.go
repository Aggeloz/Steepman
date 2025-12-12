// Package main provides HTTP client functionality for Steepman.
// This file handles making HTTP requests and parsing responses.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// httpResponseMsg is a Bubble Tea message containing the HTTP response.
// It's returned asynchronously when the HTTP request completes.
type httpResponseMsg struct {
	statusCode int    // HTTP status code (200, 404, 500, etc.)
	body       string // Response body (pretty-printed if JSON)
	err        error  // Error if the request failed
}

// sendHTTPRequest creates a Bubble Tea command that performs an HTTP request asynchronously.
// The request runs in a goroutine and returns an httpResponseMsg when complete.
//
// Parameters:
//   - method: HTTP method (GET, POST, PUT, DELETE, PATCH)
//   - url: Target URL for the request
//   - headersText: Multi-line string with headers in "Key: Value" format
//   - bodyText: Request body content (for POST, PUT, PATCH)
func sendHTTPRequest(method, url, headersText, bodyText string) tea.Cmd {
	return func() tea.Msg {
		// Create HTTP client with 30 second timeout
		client := &http.Client{
			Timeout: 30 * time.Second,
		}

		// Create HTTP request with body if applicable
		var req *http.Request
		var err error

		// Only include body for methods that typically have one
		if bodyText != "" && (method == "POST" || method == "PUT" || method == "PATCH") {
			req, err = http.NewRequest(method, url, bytes.NewBufferString(bodyText))
		} else {
			req, err = http.NewRequest(method, url, nil)
		}

		if err != nil {
			return httpResponseMsg{err: err}
		}

		// Parse headers from text format and add to request
		headers := parseHeaders(headersText)
		for key, value := range headers {
			req.Header.Set(key, value)
		}

		// Execute the HTTP request
		resp, err := client.Do(req)
		if err != nil {
			return httpResponseMsg{err: err}
		}
		defer resp.Body.Close()

		// Read the entire response body
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return httpResponseMsg{
				statusCode: resp.StatusCode,
				err:        err,
			}
		}

		// Attempt to pretty-print JSON responses for better readability
		bodyStr := string(bodyBytes)
		var prettyJSON bytes.Buffer
		if err := json.Indent(&prettyJSON, bodyBytes, "", "  "); err == nil {
			bodyStr = prettyJSON.String()
		}

		return httpResponseMsg{
			statusCode: resp.StatusCode,
			body:       bodyStr,
		}
	}
}

// parseHeaders parses a multi-line string of headers into a map.
// Expected format: "Key: Value" with one header per line.
//
// Example input:
//
//	Content-Type: application/json
//	Authorization: Bearer token123
//
// Returns: map[string]string{"Content-Type": "application/json", "Authorization": "Bearer token123"}
func parseHeaders(headersText string) map[string]string {
	headers := make(map[string]string)
	lines := strings.Split(headersText, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue // Skip empty lines
		}

		// Split on first colon to separate key and value
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			headers[key] = value
		}
	}

	return headers
}

// formatError formats an error into a user-friendly string.
// Used for displaying error messages in the response panel.
func formatError(err error) string {
	return fmt.Sprintf("Error: %v", err)
}

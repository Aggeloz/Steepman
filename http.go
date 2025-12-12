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

type httpResponseMsg struct {
	statusCode int
	body       string
	err        error
}

func sendHTTPRequest(method, url, headersText, bodyText string) tea.Cmd {
	return func() tea.Msg {
		client := &http.Client{
			Timeout: 30 * time.Second,
		}

		// Create request
		var req *http.Request
		var err error

		if bodyText != "" && (method == "POST" || method == "PUT" || method == "PATCH") {
			req, err = http.NewRequest(method, url, bytes.NewBufferString(bodyText))
		} else {
			req, err = http.NewRequest(method, url, nil)
		}

		if err != nil {
			return httpResponseMsg{err: err}
		}

		// Parse and add headers
		headers := parseHeaders(headersText)
		for key, value := range headers {
			req.Header.Set(key, value)
		}

		// Send request
		resp, err := client.Do(req)
		if err != nil {
			return httpResponseMsg{err: err}
		}
		defer resp.Body.Close()

		// Read response
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return httpResponseMsg{
				statusCode: resp.StatusCode,
				err:        err,
			}
		}

		// Try to pretty-print JSON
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

func parseHeaders(headersText string) map[string]string {
	headers := make(map[string]string)
	lines := strings.Split(headersText, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			headers[key] = value
		}
	}

	return headers
}

func formatError(err error) string {
	return fmt.Sprintf("Error: %v", err)
}

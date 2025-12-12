// Package main provides event handling and state updates for Steepman.
// This file implements the Update function, which is the heart of the Bubble Tea
// event loop. It handles all user input, mode transitions, and state changes.
//
// Key concepts:
//   - Vim-like modal editing: NORMAL mode for navigation, INSERT mode for editing
//   - Multiple view modes: splash, normal, collections, input prompts, confirmations
//   - Asynchronous HTTP requests via Bubble Tea commands
package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// Update is the core event handler for Steepman, called by Bubble Tea for every event.
// It receives messages (keyboard input, window resize, HTTP responses, etc.) and
// returns an updated model and optional command to execute.
//
// The function handles different types of messages:
//   - tea.WindowSizeMsg: Terminal resize events
//   - tea.KeyMsg: All keyboard input
//   - httpResponseMsg: Async HTTP response results
//
// Message handling follows this priority:
//  1. Window resize (updates component dimensions)
//  2. HTTP responses (updates response panel)
//  3. Splash screen dismissal (any key exits splash)
//  4. Input mode handlers (save/create/delete confirmation dialogs)
//  5. INSERT mode (pass keys to focused input field)
//  6. Collections mode navigation
//  7. NORMAL mode navigation and commands
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update component widths based on window size
		// Method buttons take ~50 chars, leave some margin
		urlWidth := m.width - 60
		if urlWidth < 40 {
			urlWidth = 40
		}
		m.urlInput.Width = urlWidth

		// Update textarea widths
		m.headers.SetWidth(m.width - 8)
		m.body.SetWidth(m.width - 8)

		return m, nil

	case httpResponseMsg:
		if msg.err != nil {
			m.response = formatError(msg.err)
			m.responseCode = 0
		} else {
			m.response = msg.body
			m.responseCode = msg.statusCode
		}
		return m, nil

	case tea.KeyMsg:
		// Handle splash screen - any key dismisses it
		if m.mode == splashMode {
			m.mode = normalMode
			m.focusCurrentPanel()
			return m, nil
		}

		// Handle input modes first
		if m.mode == saveRequestMode || m.mode == newCollectionMode {
			switch msg.String() {
			case "esc":
				m.mode = normalMode
				m.inputField.Blur()
				m.inputField.SetValue("")
				return m, nil
			case "enter":
				return m.handleInputSubmit()
			default:
				var cmd tea.Cmd
				m.inputField, cmd = m.inputField.Update(msg)
				return m, cmd
			}
		}

		// Handle delete confirmation mode
		if m.mode == confirmDeleteMode {
			switch msg.String() {
			case "y", "Y":
				return m.confirmDelete()
			case "n", "N", "esc":
				m.mode = collectionsMode
				return m, nil
			}
			return m, nil
		}

		// Collections mode navigation
		if m.mode == collectionsMode {
			switch msg.String() {
			case "esc":
				m.mode = normalMode
				return m, nil
			case "j", "down":
				return m.navigateCollectionsDown(), nil
			case "k", "up":
				return m.navigateCollectionsUp(), nil
			case "enter":
				return m.loadSelectedRequest()
			case "n":
				m.mode = newCollectionMode
				m.inputField.Placeholder = "New collection name..."
				m.inputField.Focus()
				return m, nil
			case "s":
				if len(m.collectionManager.Collections) == 0 {
					m.response = "Create a collection first (press 'n')"
					return m, nil
				}
				m.mode = saveRequestMode
				m.inputField.Placeholder = "Request name..."
				m.inputField.Focus()
				return m, nil
			case "d":
				return m.deleteSelectedCollection()
			}
		}

		// Insert mode handling
		if m.insertMode {
			switch msg.String() {
			case "esc":
				m.insertMode = false
				m.blurCurrentPanel()
				return m, nil
			default:
				// Pass all other keys to the focused input
				switch m.activePanel {
				case urlPanel:
					m.urlInput, cmd = m.urlInput.Update(msg)
					cmds = append(cmds, cmd)
				case headersPanel:
					m.headers, cmd = m.headers.Update(msg)
					cmds = append(cmds, cmd)
				case bodyPanel:
					m.body, cmd = m.body.Update(msg)
					cmds = append(cmds, cmd)
				}
				return m, tea.Batch(cmds...)
			}
		}

		// Normal mode keybindings
		switch msg.String() {
		case "q":
			m.quitting = true
			return m, tea.Quit

		case "i":
			// Enter insert mode
			m.insertMode = true
			m.focusCurrentPanel()
			return m, nil

		case "shift+c", "C":
			if m.mode == normalMode {
				m.mode = collectionsMode
			} else if m.mode == collectionsMode {
				m.mode = normalMode
			}
			return m, nil

		// Vim-like panel navigation (j/k for down/up between panels)
		case "j", "J":
			if m.activePanel < responsePanel {
				m.blurCurrentPanel()
				m.activePanel++
			}
			return m, nil

		case "k", "K":
			if m.activePanel > urlPanel {
				m.blurCurrentPanel()
				m.activePanel--
			}
			return m, nil

		// Send request
		case "ctrl+s":
			url := m.urlInput.Value()
			if url == "" {
				m.response = "Error: URL is required"
				m.responseCode = 0
				return m, nil
			}

			m.response = "Sending request..."
			m.responseCode = 0
			return m, sendHTTPRequest(
				string(m.method),
				url,
				m.headers.Value(),
				m.body.Value(),
			)

		// Method selection (h/l for cycling through methods)
		case "h":
			if m.methodIndex > 0 {
				m.methodIndex--
				m.method = getMethodByIndex(m.methodIndex)
			}
			return m, nil

		case "l":
			if m.methodIndex < 4 {
				m.methodIndex++
				m.method = getMethodByIndex(m.methodIndex)
			}
			return m, nil
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *model) blurCurrentPanel() {
	switch m.activePanel {
	case urlPanel:
		m.urlInput.Blur()
	case headersPanel:
		m.headers.Blur()
	case bodyPanel:
		m.body.Blur()
	}
}

func (m *model) focusCurrentPanel() {
	switch m.activePanel {
	case urlPanel:
		m.urlInput.Focus()
	case headersPanel:
		m.headers.Focus()
	case bodyPanel:
		m.body.Focus()
	}
}

func getMethodByIndex(index int) httpMethod {
	methods := []httpMethod{GET, POST, PUT, DELETE, PATCH}
	return methods[index]
}

// Collection navigation helpers
func (m model) navigateCollectionsDown() model {
	totalItems := m.getTotalCollectionItems()
	if totalItems > 0 && m.selectedRequest < totalItems-1 {
		m.selectedRequest++
		// Update selected collection if needed
		m.updateSelectedCollection()
	}
	return m
}

func (m model) navigateCollectionsUp() model {
	if m.selectedRequest > 0 {
		m.selectedRequest--
		m.updateSelectedCollection()
	}
	return m
}

func (m *model) updateSelectedCollection() {
	currentIndex := 0
	for i, collection := range m.collectionManager.Collections {
		if currentIndex == m.selectedRequest {
			m.selectedCollection = i
			return
		}
		currentIndex++
		if currentIndex+len(collection.Requests) > m.selectedRequest {
			m.selectedCollection = i
			return
		}
		currentIndex += len(collection.Requests)
	}
}

func (m model) getTotalCollectionItems() int {
	total := 0
	for _, collection := range m.collectionManager.Collections {
		total++ // Collection header
		total += len(collection.Requests)
	}
	return total
}

func (m model) loadSelectedRequest() (model, tea.Cmd) {
	currentIndex := 0
	for _, collection := range m.collectionManager.Collections {
		if currentIndex == m.selectedRequest {
			// Selected a collection header, skip
			return m, nil
		}
		currentIndex++

		for _, request := range collection.Requests {
			if currentIndex == m.selectedRequest {
				// Load this request
				m.method = request.Method
				m.methodIndex = getMethodIndexFromMethod(request.Method)
				m.urlInput.SetValue(request.URL)
				m.headers.SetValue(request.Headers)
				m.body.SetValue(request.Body)
				m.mode = normalMode
				m.response = ""
				m.responseCode = 0
				return m, nil
			}
			currentIndex++
		}
	}
	return m, nil
}

func (m model) handleInputSubmit() (tea.Model, tea.Cmd) {
	value := m.inputField.Value()
	if value == "" {
		m.mode = normalMode
		m.inputField.Blur()
		return m, nil
	}

	if m.mode == newCollectionMode {
		err := m.collectionManager.CreateCollection(value)
		if err != nil {
			m.response = fmt.Sprintf("Error: %v", err)
		} else {
			m.response = fmt.Sprintf("Collection '%s' created", value)
		}
	} else if m.mode == saveRequestMode {
		if m.selectedCollection >= len(m.collectionManager.Collections) {
			m.selectedCollection = 0
		}
		if len(m.collectionManager.Collections) > 0 {
			collectionName := m.collectionManager.Collections[m.selectedCollection].Name
			request := SavedRequest{
				Name:    value,
				Method:  m.method,
				URL:     m.urlInput.Value(),
				Headers: m.headers.Value(),
				Body:    m.body.Value(),
			}
			err := m.collectionManager.AddRequestToCollection(collectionName, request)
			if err != nil {
				m.response = fmt.Sprintf("Error: %v", err)
			} else {
				m.response = fmt.Sprintf("Request '%s' saved to '%s'", value, collectionName)
			}
		}
	}

	m.mode = normalMode
	m.inputField.Blur()
	m.inputField.SetValue("")
	return m, nil
}

func (m model) deleteSelectedCollection() (model, tea.Cmd) {
	if len(m.collectionManager.Collections) == 0 {
		return m, nil
	}

	// Find what's selected (collection or request) and prepare confirmation
	currentIndex := 0
	for _, collection := range m.collectionManager.Collections {
		if currentIndex == m.selectedRequest {
			// Selected a collection header - prepare to delete entire collection
			m.pendingDelete = deleteTarget{
				isCollection:   true,
				collectionName: collection.Name,
			}
			m.mode = confirmDeleteMode
			return m, nil
		}
		currentIndex++

		// Check requests in this collection
		for requestIdx, request := range collection.Requests {
			if currentIndex == m.selectedRequest {
				// Selected a request - prepare to delete just the request
				m.pendingDelete = deleteTarget{
					isCollection:   false,
					collectionName: collection.Name,
					requestIndex:   requestIdx,
					requestName:    request.Name,
				}
				m.mode = confirmDeleteMode
				return m, nil
			}
			currentIndex++
		}
	}

	return m, nil
}

func (m model) confirmDelete() (model, tea.Cmd) {
	if m.pendingDelete.isCollection {
		// Delete entire collection
		err := m.collectionManager.DeleteCollection(m.pendingDelete.collectionName)
		if err != nil {
			m.response = fmt.Sprintf("Error: %v", err)
		} else {
			m.response = fmt.Sprintf("Collection '%s' deleted", m.pendingDelete.collectionName)
			if m.selectedCollection >= len(m.collectionManager.Collections) {
				m.selectedCollection = 0
			}
			if m.selectedRequest >= m.getTotalCollectionItems() {
				m.selectedRequest = 0
			}
		}
	} else {
		// Delete just the request
		err := m.collectionManager.DeleteRequestFromCollection(
			m.pendingDelete.collectionName,
			m.pendingDelete.requestIndex,
		)
		if err != nil {
			m.response = fmt.Sprintf("Error: %v", err)
		} else {
			m.response = fmt.Sprintf("Request '%s' deleted from '%s'",
				m.pendingDelete.requestName,
				m.pendingDelete.collectionName)
			// Adjust selection if needed
			if m.selectedRequest >= m.getTotalCollectionItems() {
				m.selectedRequest--
			}
			if m.selectedRequest < 0 {
				m.selectedRequest = 0
			}
		}
	}

	m.mode = collectionsMode
	return m, nil
}

func getMethodIndexFromMethod(method httpMethod) int {
	methods := []httpMethod{GET, POST, PUT, DELETE, PATCH}
	for i, m := range methods {
		if m == method {
			return i
		}
	}
	return 0
}

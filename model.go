package main

import (
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// httpMethod represents the HTTP request method type.
type httpMethod string

// HTTP method constants supported by Steepman.
const (
	GET    httpMethod = "GET"
	POST   httpMethod = "POST"
	PUT    httpMethod = "PUT"
	DELETE httpMethod = "DELETE"
	PATCH  httpMethod = "PATCH"
)

// panel represents the different input panels in the main view.
type panel int

// Panel constants for the main view sections.
const (
	urlPanel      panel = iota // URL input panel
	headersPanel               // Headers textarea panel
	bodyPanel                  // Body textarea panel
	responsePanel              // Response display panel (read-only)
)

// viewMode represents the different modes/screens the application can be in.
type viewMode int

// View mode constants for different application states.
const (
	splashMode        viewMode = iota // Initial splash screen with ASCII art
	normalMode                         // Main request editing mode
	collectionsMode                    // Collections browser/management mode
	saveRequestMode                    // Prompt for saving a request
	newCollectionMode                  // Prompt for creating a new collection
	confirmDeleteMode                  // Confirmation dialog for deletions
)

// deleteTarget holds information about what is being deleted.
// Used when confirming deletions in confirmDeleteMode.
type deleteTarget struct {
	isCollection   bool   // true if deleting a collection, false if deleting a request
	collectionName string // name of the collection being deleted or containing the request
	requestIndex   int    // index of the request being deleted (if isCollection is false)
	requestName    string // name of the request being deleted (if isCollection is false)
}

// model holds the entire application state for Steepman.
// This is the core data structure used by the Bubble Tea framework.
type model struct {
	width  int // Terminal width
	height int // Terminal height

	// Current focus
	activePanel panel // Currently focused panel in the UI

	// HTTP Request fields
	method      httpMethod         // Selected HTTP method (GET, POST, etc.)
	methodIndex int                // Index of the current method for h/l navigation
	urlInput    textinput.Model    // URL input field
	headers     textarea.Model     // Headers input area
	body        textarea.Model     // Request body input area

	// Response
	response     string // HTTP response body (formatted)
	responseCode int    // HTTP status code from the last request

	// Collections
	collectionManager  *CollectionManager // Manages loading/saving request collections
	showCollections    bool               // Whether to show collections panel
	selectedCollection int                // Currently selected collection index
	selectedRequest    int                // Currently selected request index in collections view
	mode               viewMode           // Current application mode/screen
	inputField         textinput.Model    // Generic input field for prompts
	pendingDelete      deleteTarget       // Information about item pending deletion

	// State
	insertMode bool // true when in Vim-like INSERT mode, false for NORMAL mode
	quitting   bool // true when application is quitting
}

// initialModel creates and returns the initial application state.
// This is called once at startup to set up the default configuration.
func initialModel() model {
	// Create URL input field
	ti := textinput.New()
	ti.Placeholder = "https://api.example.com/endpoint"
	ti.Width = 80

	// Create headers textarea
	headers := textarea.New()
	headers.Placeholder = "Content-Type: application/json\nAuthorization: Bearer token"
	headers.SetHeight(5)

	// Create body textarea
	body := textarea.New()
	body.Placeholder = "{\n  \"key\": \"value\"\n}"
	body.SetHeight(10)

	// Create generic input field for prompts (save requests, new collections, etc.)
	inputField := textinput.New()
	inputField.Width = 40

	// Initialize collection manager
	cm, err := NewCollectionManager()
	if err != nil {
		// If we can't create collection manager, continue without it
		cm = &CollectionManager{Collections: make([]Collection, 0)}
	}

	// Return initialized model with default values
	return model{
		method:             GET,
		methodIndex:        0,
		urlInput:           ti,
		headers:            headers,
		body:               body,
		activePanel:        urlPanel,
		response:           "",
		collectionManager:  cm,
		showCollections:    true,
		selectedCollection: 0,
		selectedRequest:    0,
		mode:               splashMode, // Start with splash screen
		inputField:         inputField,
	}
}

// Init is called by Bubble Tea when the program starts.
// It returns an initial command to execute (in this case, cursor blinking).
func (m model) Init() tea.Cmd {
	return textinput.Blink
}

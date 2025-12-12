package main

import (
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type httpMethod string

const (
	GET    httpMethod = "GET"
	POST   httpMethod = "POST"
	PUT    httpMethod = "PUT"
	DELETE httpMethod = "DELETE"
	PATCH  httpMethod = "PATCH"
)

type panel int

const (
	urlPanel panel = iota
	headersPanel
	bodyPanel
	responsePanel
)

type viewMode int

const (
	splashMode viewMode = iota
	normalMode
	collectionsMode
	saveRequestMode
	newCollectionMode
	confirmDeleteMode
)

type deleteTarget struct {
	isCollection  bool
	collectionName string
	requestIndex   int
	requestName    string
}

type model struct {
	width  int
	height int

	// Current focus
	activePanel panel

	// HTTP Request fields
	method      httpMethod
	methodIndex int
	urlInput    textinput.Model
	headers     textarea.Model
	body        textarea.Model

	// Response
	response     string
	responseCode int

	// Collections
	collectionManager    *CollectionManager
	showCollections      bool
	selectedCollection   int
	selectedRequest      int
	mode                 viewMode
	inputField           textinput.Model
	pendingDelete        deleteTarget

	// State
	quitting bool
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "https://api.example.com/endpoint"
	ti.Focus()
	ti.Width = 80

	headers := textarea.New()
	headers.Placeholder = "Content-Type: application/json\nAuthorization: Bearer token"
	headers.SetHeight(5)

	body := textarea.New()
	body.Placeholder = "{\n  \"key\": \"value\"\n}"
	body.SetHeight(10)

	inputField := textinput.New()
	inputField.Width = 40

	cm, err := NewCollectionManager()
	if err != nil {
		// If we can't create collection manager, continue without it
		cm = &CollectionManager{Collections: make([]Collection, 0)}
	}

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
		mode:               splashMode,
		inputField:         inputField,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

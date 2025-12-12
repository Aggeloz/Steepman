// Package main provides UI rendering for Steepman.
// This file implements the View function and all sub-rendering functions
// for different screens and components.
//
// Rendering architecture:
//   - View() is the main entry point, called by Bubble Tea to render the UI
//   - Different view modes route to specialized rendering functions
//   - All styling uses Lipgloss for consistent appearance
//   - The Catppuccin Mocha color scheme is applied throughout
package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View is the main render function called by Bubble Tea to display the UI.
// It routes to specialized rendering functions based on the current mode.
//
// Rendering priority (first match wins):
//  1. Quitting message (if application is exiting)
//  2. Splash screen (splashMode)
//  3. Delete confirmation dialog (confirmDeleteMode)
//  4. Collections browser (collectionsMode)
//  5. Input prompts (saveRequestMode, newCollectionMode)
//  6. Main request editor (normalMode)
//
// Returns a string containing the entire screen to be rendered.
func (m model) View() string {
	// Show goodbye message when exiting
	if m.quitting {
		return "Goodbye!\n"
	}

	// Route to appropriate view based on mode
	// Show splash screen with ASCII art
	if m.mode == splashMode {
		return m.renderSplashScreen()
	}

	// Show delete confirmation dialog
	if m.mode == confirmDeleteMode {
		return m.renderConfirmDeleteView()
	}

	// Show collections browser/manager
	if m.mode == collectionsMode {
		return m.renderCollectionsView()
	}

	// Show input prompts for saving/creating
	if m.mode == saveRequestMode || m.mode == newCollectionMode {
		return m.renderInputView()
	}

	var s strings.Builder

	// Title
	s.WriteString(titleStyle.Render("🏔️  STEEPMAN - API Client"))
	s.WriteString("\n\n")

	// Method selector and URL on same line, properly aligned
	methodRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.renderMethodSelector(),
		"  ",
		m.renderURLPanel(),
	)
	s.WriteString(methodRow)
	s.WriteString("\n\n")

	// Headers panel
	s.WriteString(m.renderHeadersPanel())
	s.WriteString("\n")

	// Body panel
	s.WriteString(m.renderBodyPanel())
	s.WriteString("\n")

	// Response panel
	s.WriteString(m.renderResponsePanel())
	s.WriteString("\n")

	// Help text
	s.WriteString(m.renderHelp())

	return s.String()
}

func (m model) renderMethodSelector() string {
	methods := []httpMethod{GET, POST, PUT, DELETE, PATCH}
	var methodsRendered []string

	for i, method := range methods {
		if i == m.methodIndex {
			methodsRendered = append(methodsRendered, activeMethodStyle.Render(string(method)))
		} else {
			methodsRendered = append(methodsRendered, methodStyle.Render(string(method)))
		}
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, methodsRendered...)
}

func (m model) renderURLPanel() string {
	style := panelStyle
	if m.activePanel == urlPanel {
		style = activePanelStyle
	}

	content := labelStyle.Render("URL: ") + m.urlInput.View()
	return style.Render(content)
}

func (m model) renderHeadersPanel() string {
	style := panelStyle
	if m.activePanel == headersPanel {
		style = activePanelStyle
	}

	title := labelStyle.Render("Headers")
	content := fmt.Sprintf("%s\n%s", title, m.headers.View())
	return style.Width(m.width - 4).Render(content)
}

func (m model) renderBodyPanel() string {
	style := panelStyle
	if m.activePanel == bodyPanel {
		style = activePanelStyle
	}

	title := labelStyle.Render("Body")
	content := fmt.Sprintf("%s\n%s", title, m.body.View())
	return style.Width(m.width - 4).Render(content)
}

func (m model) renderResponsePanel() string {
	style := panelStyle
	if m.activePanel == responsePanel {
		style = activePanelStyle
	}

	var title string
	if m.responseCode > 0 {
		statusStyle := statusCodeStyle
		if m.responseCode >= 400 {
			statusStyle = statusStyle.Foreground(errorColor)
		}
		title = responseHeaderStyle.Render("Response ") + statusStyle.Render(fmt.Sprintf("%d", m.responseCode))
	} else {
		title = responseHeaderStyle.Render("Response")
	}

	content := fmt.Sprintf("%s\n%s", title, m.response)
	return style.Width(m.width - 4).Height(8).Render(content)
}

func (m model) renderHelp() string {
	var s strings.Builder

	// Mode indicator
	var modeIndicator string
	if m.mode == normalMode {
		if m.insertMode {
			modeStyle := lipgloss.NewStyle().
				Foreground(accentColor).
				Bold(true)
			modeIndicator = modeStyle.Render("-- INSERT --")
		} else {
			modeStyle := lipgloss.NewStyle().
				Foreground(successColor).
				Bold(true)
			modeIndicator = modeStyle.Render("-- NORMAL --")
		}
		s.WriteString(modeIndicator)
		s.WriteString("  ")
	}

	// Help text
	var help []string
	if m.mode == normalMode {
		if m.insertMode {
			help = []string{
				"esc: normal mode",
				"type to edit",
			}
		} else {
			help = []string{
				"i: insert mode",
				"h/l: cycle methods",
				"j/k: switch panels",
				"C: collections",
				"ctrl+s: send",
				"q: quit",
			}
		}
	}

	s.WriteString(helpStyle.Render(strings.Join(help, " • ")))

	return s.String()
}

func (m model) renderCollectionsView() string {
	var s strings.Builder

	// Title
	s.WriteString(titleStyle.Render("📚 Collections"))
	s.WriteString("\n\n")

	if len(m.collectionManager.Collections) == 0 {
		s.WriteString(panelStyle.Render("No collections yet. Press 'n' to create one."))
		s.WriteString("\n\n")
	} else {
		// Render collections tree
		currentIndex := 0
		for _, collection := range m.collectionManager.Collections {
			// Collection header
			collectionStyle := labelStyle
			if currentIndex == m.selectedRequest {
				collectionStyle = collectionStyle.Background(primaryColor).Foreground(baseColor)
			}
			s.WriteString(collectionStyle.Render(fmt.Sprintf("📁 %s", collection.Name)))
			s.WriteString("\n")
			currentIndex++

			// Requests in collection
			for _, request := range collection.Requests {
				requestStyle := lipgloss.NewStyle().Foreground(textColor)
				if currentIndex == m.selectedRequest {
					requestStyle = requestStyle.Background(primaryColor).Foreground(baseColor).Bold(true)
				}

				methodColor := accentColor
				if request.Method == GET {
					methodColor = successColor
				} else if request.Method == DELETE {
					methodColor = errorColor
				}

				methodBadge := lipgloss.NewStyle().
					Foreground(methodColor).
					Bold(true).
					Render(fmt.Sprintf("[%s]", request.Method))

				line := fmt.Sprintf("  %s %s", methodBadge, request.Name)
				s.WriteString(requestStyle.Render(line))
				s.WriteString("\n")
				currentIndex++
			}
			s.WriteString("\n")
		}
	}

	// Help text
	help := []string{
		"j/k: navigate",
		"enter: load",
		"n: new collection",
		"s: save request",
		"d: delete",
		"esc: back",
	}
	s.WriteString("\n")
	s.WriteString(helpStyle.Render(strings.Join(help, " • ")))

	return s.String()
}

func (m model) renderInputView() string {
	var s strings.Builder

	title := "Save Request"
	if m.mode == newCollectionMode {
		title = "New Collection"
	}

	s.WriteString(titleStyle.Render(title))
	s.WriteString("\n\n")

	if m.mode == saveRequestMode && len(m.collectionManager.Collections) > 0 {
		s.WriteString(labelStyle.Render(fmt.Sprintf("Collection: %s",
			m.collectionManager.Collections[m.selectedCollection].Name)))
		s.WriteString("\n\n")
	}

	s.WriteString(m.inputField.View())
	s.WriteString("\n\n")

	s.WriteString(helpStyle.Render("enter: confirm • esc: cancel"))

	return s.String()
}

func (m model) renderConfirmDeleteView() string {
	var s strings.Builder

	// Title with warning
	warningStyle := titleStyle.Foreground(errorColor)
	s.WriteString(warningStyle.Render("⚠️  Confirm Delete"))
	s.WriteString("\n\n")

	// Show what will be deleted
	var message string
	if m.pendingDelete.isCollection {
		message = fmt.Sprintf("Are you sure you want to delete the collection '%s'?\n",
			m.pendingDelete.collectionName)
		message += "This will delete all requests in this collection."
	} else {
		message = fmt.Sprintf("Are you sure you want to delete the request '%s'\nfrom collection '%s'?",
			m.pendingDelete.requestName,
			m.pendingDelete.collectionName)
	}

	messageStyle := lipgloss.NewStyle().
		Foreground(textColor).
		Width(60).
		Padding(1, 2)

	s.WriteString(messageStyle.Render(message))
	s.WriteString("\n\n")

	// Help text
	helpText := lipgloss.NewStyle().
		Foreground(mutedColor).
		Render("y: confirm delete • n/esc: cancel")

	s.WriteString(helpText)

	return s.String()
}

func (m model) renderSplashScreen() string {
	// Coffee cup ASCII art
	coffeeArt := `       
		( (
     ) )
    .........
    |       |]
    \       /
     ` +
		"`-----'`"

	// Steepman ASCII art
	logoArt := `
   _____ __                                      
  / ___// /____  ___  ____  ____ ___  ____ _____ 
  \__ \/ __/ _ \/ _ \/ __ \/ __ ` + "`" + `__ \/ __ ` + "`" + `/ __ \
 ___/ / /_/  __/  __/ /_/ / / / / / / /_/ / / / /
/____/\__/\___/\___/ .___/_/ /_/ /_/\__,_/_/ /_/ 
                  /_/                            
`

	// Style the ASCII art
	coffeeStyle := lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true).
		Align(lipgloss.Center)

	logoStyle := lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Align(lipgloss.Center)

	taglineStyle := lipgloss.NewStyle().
		Foreground(secondaryColor).
		Italic(true).
		Align(lipgloss.Center)

	helpTextStyle := lipgloss.NewStyle().
		Foreground(mutedColor).
		Align(lipgloss.Center)

	// Build the content
	var content strings.Builder
	content.WriteString(coffeeStyle.Render(coffeeArt))
	content.WriteString("\n\n")
	content.WriteString(logoStyle.Render(logoArt))
	content.WriteString("\n\n")
	content.WriteString(taglineStyle.Render("A TUI API Client with Vim-like Navigation"))
	content.WriteString("\n\n")
	content.WriteString(helpTextStyle.Render("Press any key to continue..."))

	// Center the entire splash screen
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content.String(),
	)
}

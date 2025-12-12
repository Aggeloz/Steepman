// Package main provides styling definitions for Steepman's UI.
// All styles use the Catppuccin Mocha color scheme for a cohesive appearance.
package main

import "github.com/charmbracelet/lipgloss"

var (
	// Color Palette - Catppuccin Mocha Theme
	// These colors provide a warm, comfortable dark theme for the terminal UI
	primaryColor   = lipgloss.Color("#cba6f7") // Mauve - Used for highlights and active elements
	secondaryColor = lipgloss.Color("#f5c2e7") // Pink - Used for labels and secondary emphasis
	accentColor    = lipgloss.Color("#f9e2af") // Yellow - Used for warnings and method badges
	mutedColor     = lipgloss.Color("#6c7086") // Overlay0 - Used for inactive elements and help text
	successColor   = lipgloss.Color("#a6e3a1") // Green - Used for success states and responses
	errorColor     = lipgloss.Color("#f38ba8") // Red - Used for error states and warnings
	baseColor      = lipgloss.Color("#1e1e2e") // Base - Dark background color
	surfaceColor   = lipgloss.Color("#313244") // Surface0 - Slightly elevated surface color
	textColor      = lipgloss.Color("#cdd6f4") // Text - Primary text color

	// Style Definitions

	// titleStyle is used for main headings and screen titles
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(primaryColor).
		MarginBottom(1)

	// panelStyle is the default style for inactive input panels
	panelStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(mutedColor).
		Padding(0, 1).
		MarginBottom(1)

	// activePanelStyle is used for the currently focused/active panel
	activePanelStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(0, 1).
		MarginBottom(1)

	// methodStyle is used for inactive HTTP method buttons
	methodStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(accentColor).
		Width(8)

	// activeMethodStyle is used for the currently selected HTTP method
	activeMethodStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(baseColor).
		Background(accentColor).
		Width(8).
		Align(lipgloss.Center)

	// labelStyle is used for field labels (URL, Headers, Body, etc.)
	labelStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(secondaryColor)

	// helpStyle is used for help text and keybinding hints
	helpStyle = lipgloss.NewStyle().
		Foreground(mutedColor).
		MarginTop(1)

	// responseHeaderStyle is used for the response panel header
	responseHeaderStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(successColor)

	// statusCodeStyle is used for HTTP status code badges in responses
	statusCodeStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(successColor).
		Background(surfaceColor).
		Padding(0, 1)
)

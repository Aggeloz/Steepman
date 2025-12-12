package main

import "github.com/charmbracelet/lipgloss"

var (
	// Catppuccin Mocha Colors
	primaryColor   = lipgloss.Color("#cba6f7") // Mauve
	secondaryColor = lipgloss.Color("#f5c2e7") // Pink
	accentColor    = lipgloss.Color("#f9e2af") // Yellow
	mutedColor     = lipgloss.Color("#6c7086") // Overlay0
	successColor   = lipgloss.Color("#a6e3a1") // Green
	errorColor     = lipgloss.Color("#f38ba8") // Red
	baseColor      = lipgloss.Color("#1e1e2e") // Base
	surfaceColor   = lipgloss.Color("#313244") // Surface0
	textColor      = lipgloss.Color("#cdd6f4") // Text

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			MarginBottom(1)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(mutedColor).
			Padding(0, 1).
			MarginBottom(1)

	activePanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(primaryColor).
				Padding(0, 1).
				MarginBottom(1)

	methodStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor).
			Width(8)

	activeMethodStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(baseColor).
				Background(accentColor).
				Width(8).
				Align(lipgloss.Center)

	labelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(secondaryColor)

	helpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)

	responseHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(successColor)

	statusCodeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(successColor).
			Background(surfaceColor).
			Padding(0, 1)
)

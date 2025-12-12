// Steepman is a TUI (Terminal User Interface) API client inspired by Postman.
// It provides a vim-like interface for making HTTP requests, managing collections,
// and viewing responses, all from the terminal.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

// main is the entry point for the Steepman application.
// It initializes the Bubble Tea program with the initial model and starts the TUI.
func main() {
	// Create a new Bubble Tea program with:
	// - initialModel: the starting state of the application
	// - tea.WithAltScreen: use alternate screen buffer (restores terminal on exit)
	// - tea.WithMouseCellMotion: enable mouse support
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	// Run the program and handle any errors
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}

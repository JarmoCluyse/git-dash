package ui

import "github.com/charmbracelet/lipgloss"

// Styles for the UI (hardcoded, no theming for MVP)
var (
	// Title style
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("62")).
			MarginBottom(1)

	// List item styles
	normalItemStyle = lipgloss.NewStyle().
			PaddingLeft(1)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("170")).
				Bold(true).
				PaddingLeft(1)

	// Status styles
	statusCleanStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("34")) // Green

	statusDirtyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("220")) // Yellow

	statusAheadStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("33")) // Blue

	statusConflictStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")) // Red

	statusErrorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")) // Red

	// Help style
	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1)

	// Loading style
	loadingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true)
)

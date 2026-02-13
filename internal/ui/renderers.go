package ui

import (
	"fmt"
	"strings"
)

// renderLoading renders the loading state
func renderLoading(m Model) string {
	var b strings.Builder

	b.WriteString(loadingStyle.Render("Loading repositories..."))
	b.WriteString("\n\n")
	b.WriteString("Please wait while git-dash scans your configured repositories.")

	return b.String()
}

// renderError renders an error state
func renderError(m Model) string {
	var b strings.Builder

	b.WriteString(statusErrorStyle.Render("Error"))
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf("An error occurred: %v", m.err))
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("Press q to quit"))

	return b.String()
}

// renderList renders the main list view with repositories
func renderList(m Model) string {
	var b strings.Builder

	// Render the list
	listView := m.list.View()
	b.WriteString(formatListView(listView))

	// Render custom help
	b.WriteString("\n")
	b.WriteString(renderHelp())

	return b.String()
}

// renderHelp renders the help/keybindings section
func renderHelp() string {
	help := []string{
		"q: quit",
		"r: refresh",
		"↑/↓: navigate",
	}

	return helpStyle.Render(strings.Join(help, " • "))
}

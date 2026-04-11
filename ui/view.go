package ui

import (
	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	s := "What should we buy at the market?\n\n"
	s += "\nPress q to quit.\n"

	return tea.NewView(s)
}

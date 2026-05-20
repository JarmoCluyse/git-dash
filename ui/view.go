package ui

import (
	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	s := m.pages["home"].String()
	t := tea.NewView(s)
	t.AltScreen = true
	return t
}

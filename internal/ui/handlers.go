package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// handleResize handles window resize events
func handleResize(m Model, msg tea.WindowSizeMsg) (Model, tea.Cmd) {
	m.width = msg.Width
	m.height = msg.Height

	if m.ready {
		// Update list dimensions
		updateListSize(&m.list, m.width, m.height-4) // Reserve space for help
	}

	return m, nil
}

// handleKeyPress handles keyboard input
func handleKeyPress(m Model, msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle global keys
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "r":
		// Refresh all repositories
		if m.ready && len(m.repos) > 0 {
			return m, refreshAllCmd(m.gitExecutor, m.repos)
		}
		return m, nil

	case "?":
		// Toggle help (future enhancement)
		return m, nil
	}

	// Delegate other keys to the list
	if m.ready {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	return m, nil
}

// handleReposLoaded handles the repoLoadedMsg when repositories finish loading
func handleReposLoaded(m Model, msg repoLoadedMsg) (Model, tea.Cmd) {
	m.loading = false

	if msg.err != nil {
		m.err = msg.err
		return m, nil
	}

	m.repos = msg.repos

	// Create the list with loaded repos
	m.list = createList(m.repos, m.width, m.height-4)
	m.ready = true

	// Start refresh timer
	return m, startRefreshTimer()
}

// handleRefreshComplete handles the refreshCompleteMsg when status refresh finishes
func handleRefreshComplete(m Model, msg refreshCompleteMsg) (Model, tea.Cmd) {
	// Update list with refreshed repos
	if m.ready {
		items := buildListItems(m.repos)
		m.list.SetItems(items)
	}

	return m, nil
}

// handleRefreshTick handles periodic refresh timer ticks
func handleRefreshTick(m Model, msg tickMsg) (Model, tea.Cmd) {
	// Trigger refresh and restart timer
	if m.ready && len(m.repos) > 0 {
		return m, tea.Batch(
			refreshAllCmd(m.gitExecutor, m.repos),
			startRefreshTimer(),
		)
	}
	return m, startRefreshTimer()
}

// handleError handles error messages
func handleError(m Model, msg errMsg) (Model, tea.Cmd) {
	m.err = msg.err
	return m, nil
}

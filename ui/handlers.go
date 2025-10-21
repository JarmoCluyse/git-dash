package ui

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/internal/config"
	"github.com/jarmocluyse/git-dash/internal/repomanager"
	"github.com/jarmocluyse/git-dash/internal/theme"
	"github.com/jarmocluyse/git-dash/ui/handlers"
	handlerTypes "github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// CreateInitialModel creates and returns an initial Model with default configuration.
func CreateInitialModel(configService config.ConfigService, repoManager *repomanager.RepoManager, themeService theme.Service) Model {
	factory := NewModelFactory()
	return factory.CreateInitialModel(configService, repoManager, themeService)
}

// Init initializes the Model and returns commands to run on startup.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.updateRepositoryStatuses(),
		tea.WindowSize(),
	)
}

// updateRepositoryStatuses creates a command that updates the status of all repositories.
// Update handles incoming messages and updates the model accordingly.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)
	case StatusUpdateComplete:
		return m.handleStatusUpdate(msg)
	case tea.WindowSizeMsg:
		m.SizeService.UpdateSize(msg.Width, msg.Height)
		return m, nil
	}
	return m, nil
}

// handleKeyPress processes keyboard input and returns updated model and commands.
func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Try new handler service first
	if result, err := m.tryNewHandlerService(msg); err == nil && result != nil && result.Handled {
		// Handle special model markers
		if result.Model != nil {
			if marker, ok := result.Model.(string); ok {
				switch marker {
				case "toggle_help":
					m.ShowHelpModal = !m.ShowHelpModal
					return m, result.Command
				case "close_help":
					m.ShowHelpModal = false
					return m, result.Command
				case "move_cursor_up":
					handler := NewNavigationHandler()
					return handler.MoveCursorUp(m), result.Command
				case "move_cursor_down":
					handler := NewNavigationHandler()
					return handler.MoveCursorDown(m), result.Command
				case "enter_details":
					navigableItems := m.getNavigableItems()
					if m.Cursor < len(navigableItems) {
						selectedItem := navigableItems[m.Cursor]
						if selectedItem.Type == "repository" || selectedItem.Type == "worktree" {
							m.State = DetailsView
							m.SelectedNavItem = &selectedItem
						}
					}
					return m, result.Command
				case "enter_settings":
					m.State = SettingsView
					m.PreviousState = ListView
					return m, result.Command
				case "discover_worktrees":
					// Use new model method
					return m.discoverWorktrees()
				case "refresh_repositories":
					return m, m.updateRepositoryStatuses()
				case "open_file_manager":
					// Use new model method
					return m.openInFileManager()
				case "exit_settings":
					// Return to previous state (usually ListView)
					m.State = m.PreviousState
					return m, result.Command
				case "return_to_list":
					// Return to list view from details
					m.State = ListView
					m.SelectedNavItem = nil
					return m, result.Command
				case "return_to_settings":
					// Return to settings from action config
					m.State = SettingsView
					return m, result.Command
				case "settings_cursor_up", "settings_cursor_down", "settings_enter", "settings_nav_left", "settings_nav_right":
					return m.handleSettingsNavigation(marker, msg)
				case "action_config_cursor_up", "action_config_cursor_down", "action_config_edit", "action_config_add", "action_config_delete":
					// TODO: Implement proper action config operations
					return m, result.Command
				default:
					// Handle configurable actions
					if marker, ok := result.Model.(string); ok && len(marker) > 20 && marker[:20] == "configurable_action:" {
						keyStr := marker[20:]
						newModel, cmd, _ := m.executeConfiguredAction(keyStr)
						return newModel, cmd
					}
				}
			}
			// Update the model if the handler returned a model
			if newModel, ok := result.Model.(Model); ok {
				return newModel, result.Command
			}
		}
		// If no model returned but handler succeeded, return current model with command
		return m, result.Command
	}

	// Check for configurable actions if we're in ListView
	if m.State == ListView {
		if newModel, cmd, handled := m.executeConfiguredAction(msg.String()); handled {
			return newModel, cmd
		}
	}

	// Fallback: unhandled key, return unchanged model
	return m, nil
}

// tryNewHandlerService attempts to handle the key using the new handler service.
func (m Model) tryNewHandlerService(msg tea.KeyMsg) (*handlerTypes.HandlerResult, error) {
	// Create handler context
	factory := handlers.NewFactory(m.ConfigService, m.ThemeService, m.SizeService, m.RepoManager)
	serviceContainer := factory.CreateServiceContainer()

	ctx := &handlerTypes.HandlerContext{
		Key:       msg,
		ViewState: m.getHandlerViewState(),
		Services:  serviceContainer,
	}

	// Try to handle with new service
	return m.HandlerService.HandleKeyPress(ctx)
}

// getHandlerViewState converts current state to handler ViewState, accounting for help modal.
func (m Model) getHandlerViewState() handlerTypes.ViewState {
	if m.ShowHelpModal {
		return handlerTypes.HelpModal
	}
	return m.State // Already same type due to type alias
}

// handleSettingsNavigation handles settings-specific navigation and operations
func (m Model) handleSettingsNavigation(action string, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch action {
	case "settings_cursor_up":
		// For theme section, use scroll logic like main navigation
		if m.SettingsSection == "theme" {
			if m.SettingsCursor > 0 {
				m.SettingsCursor--
				if m.SettingsCursor < m.ScrollOffset {
					m.ScrollOffset = m.SettingsCursor
				}
			}
		} else {
			// For other sections, use simple cursor movement
			if m.SettingsCursor > 0 {
				m.SettingsCursor--
			}
		}
		return m, nil
	case "settings_cursor_down":
		maxCursor := m.getSettingsMaxCursor()
		if m.SettingsCursor < maxCursor {
			m.SettingsCursor++
			// For theme section, use scroll logic like main navigation
			if m.SettingsSection == "theme" {
				visibleItems := m.getSettingsVisibleItemCount()
				if m.SettingsCursor >= m.ScrollOffset+visibleItems {
					m.ScrollOffset = m.SettingsCursor - visibleItems + 1
				}
			}
		}
		return m, nil
	case "settings_nav_left":
		// Switch to previous section
		sections := []string{"repositories", "actions", "theme"}
		for i, section := range sections {
			if section == m.SettingsSection && i > 0 {
				m.SettingsSection = sections[i-1]
				m.SettingsCursor = 0
				m.ScrollOffset = 0 // Reset scroll when switching sections
				break
			}
		}
		return m, nil
	case "settings_nav_right":
		// Switch to next section
		sections := []string{"repositories", "actions", "theme"}
		for i, section := range sections {
			if section == m.SettingsSection && i < len(sections)-1 {
				m.SettingsSection = sections[i+1]
				m.SettingsCursor = 0
				m.ScrollOffset = 0 // Reset scroll when switching sections
				break
			}
		}
		return m, nil
	case "settings_enter":
		// Handle enter action based on current section
		return m.handleSettingsEnter()
	}
	return m, nil
}

// getSettingsMaxCursor returns the maximum cursor position for the current settings section
func (m Model) getSettingsMaxCursor() int {
	switch m.SettingsSection {
	case "repositories":
		repos := m.RepoManager.GetItems()
		return len(repos) - 1
	case "actions":
		if m.Config != nil {
			return len(m.Config.Keybindings.Actions) - 1
		}
		return 0
	case "theme":
		// Count theme items
		return m.getThemeItemCount() - 1
	}
	return 0
}

// getThemeItemCount returns the total number of theme items
func (m Model) getThemeItemCount() int {
	// This should match the count from the settings renderer
	// Colors (11) + Status indicators (12) + Repository icons (3) + UI icons (6) = 32
	return 32
}

// getSettingsVisibleItemCount returns the number of visible items for settings sections
func (m Model) getSettingsVisibleItemCount() int {
	if m.SettingsSection == "theme" {
		// Calculate based on available height, similar to theme renderer
		height := m.SizeService.GetHeight()
		headerLines := 8 // git-dash title + spacing + "Settings" + navigation + section title + empty line
		helpLines := 1
		availableHeight := height - headerLines - helpLines
		categoryHeaderSpace := 8 // 4 categories * 2 lines each
		itemsPerScreen := availableHeight - categoryHeaderSpace
		if itemsPerScreen < 5 {
			itemsPerScreen = 5
		}
		return itemsPerScreen
	}
	// For other sections, return a reasonable default
	return 10
}

// handleSettingsEnter handles enter key in settings based on current section and cursor
func (m Model) handleSettingsEnter() (tea.Model, tea.Cmd) {
	switch m.SettingsSection {
	case "repositories":
		// For repositories, enter could trigger repository operations
		// For now, just return unchanged
		return m, nil
	case "actions":
		// Enter action config view
		if m.Config != nil && m.SettingsCursor < len(m.Config.Keybindings.Actions) {
			m.State = ActionConfigView
			m.ActionConfigCursor = 0
			if m.SettingsCursor < len(m.Config.Keybindings.Actions) {
				m.ActionConfigAction = &m.Config.Keybindings.Actions[m.SettingsCursor]
			}
		}
		return m, nil
	case "theme":
		// Start theme editing
		m.ThemeEditMode = true
		m.ThemeEditItemIndex = m.SettingsCursor
		m.ThemeEditValue = m.getThemeValueAtCursor()
		return m, nil
	}
	return m, nil
}

// getThemeValueAtCursor returns the current theme value at the cursor position
func (m Model) getThemeValueAtCursor() string {
	// This would need to map cursor position to actual theme values
	// For now, return empty string as placeholder
	return ""
}

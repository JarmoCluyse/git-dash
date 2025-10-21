package handlers

import (
	"testing"

	"github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/ui/handlers/commands"
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
	"github.com/jarmocluyse/git-dash/ui/handlers/views"
)

func TestIntegration(t *testing.T) {
	// Create a fully configured handler service using the factory pattern
	service := NewManager()

	// Register global actions
	quitAction := commands.NewQuitAction()
	helpAction := commands.NewHelpToggleAction()

	for _, key := range quitAction.KeyBindings() {
		service.RegisterGlobalAction(key, quitAction)
	}
	for _, key := range helpAction.KeyBindings() {
		service.RegisterGlobalAction(key, helpAction)
	}

	// Register all view handlers
	helpHandler := views.NewHelpHandler()
	detailsHandler := views.NewDetailsHandler()
	listHandler := views.NewListViewHandler()
	settingsHandler := views.NewSettingsViewHandler()

	service.RegisterViewHandler(helpHandler.ViewState(), helpHandler)
	service.RegisterViewHandler(detailsHandler.ViewState(), detailsHandler)
	service.RegisterViewHandler(listHandler.ViewState(), listHandler)
	service.RegisterViewHandler(settingsHandler.ViewState(), settingsHandler)

	t.Run("ListView navigation", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}},
			ViewState: types.ListView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected 'j' key to be handled in ListView")
		}
		if result.Model != "move_cursor_down" {
			t.Errorf("Expected model marker 'move_cursor_down', got: %v", result.Model)
		}
	})

	t.Run("ListView enter settings", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}},
			ViewState: types.ListView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected 's' key to be handled in ListView")
		}
		if result.Model != "enter_settings" {
			t.Errorf("Expected model marker 'enter_settings', got: %v", result.Model)
		}
	})

	t.Run("SettingsView navigation", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}},
			ViewState: types.SettingsView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected 'k' key to be handled in SettingsView")
		}
		if result.Model != "settings_cursor_up" {
			t.Errorf("Expected model marker 'settings_cursor_up', got: %v", result.Model)
		}
	})

	t.Run("SettingsView exit", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyEsc},
			ViewState: types.SettingsView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected 'esc' key to be handled in SettingsView")
		}
		if result.Model != "exit_settings" {
			t.Errorf("Expected model marker 'exit_settings', got: %v", result.Model)
		}
	})

	t.Run("Global help toggle works across views", func(t *testing.T) {
		// Test help toggle in ListView
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}},
			ViewState: types.ListView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected '?' key to be handled as global action")
		}

		// Test help toggle in SettingsView
		ctx.ViewState = types.SettingsView
		result, err = service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected '?' key to be handled as global action in SettingsView")
		}
	})

	t.Run("Fallback to unhandled", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}},
			ViewState: types.ListView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if result.Handled {
			t.Error("Expected 'x' key to not be handled, allowing fallback")
		}
	})
}

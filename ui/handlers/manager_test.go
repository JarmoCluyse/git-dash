package handlers

import (
	"testing"

	"github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/ui/handlers/commands"
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
	"github.com/jarmocluyse/git-dash/ui/handlers/views"
)

func TestHandlerService(t *testing.T) {
	// Create a new handler service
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

	// Register view handlers
	helpHandler := views.NewHelpHandler()
	detailsHandler := views.NewDetailsHandler()

	service.RegisterViewHandler(helpHandler.ViewState(), helpHandler)
	service.RegisterViewHandler(detailsHandler.ViewState(), detailsHandler)

	// Test global action handling
	t.Run("Global quit action", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}},
			ViewState: types.ListView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected key to be handled")
		}
		if result.Command == nil {
			t.Error("Expected quit command to be set")
		}
	})

	// Test help modal handler
	t.Run("Help modal handler", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyEsc},
			ViewState: types.HelpModal,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if !result.Handled {
			t.Error("Expected escape key to be handled in help modal")
		}
	})

	// Test view handler retrieval
	t.Run("View handler retrieval", func(t *testing.T) {
		handler := service.GetViewHandler(types.HelpModal)
		if handler == nil {
			t.Error("Expected to find help modal handler")
		}
		if !handler.CanHandle(types.HelpModal) {
			t.Error("Handler should be able to handle help modal")
		}
	})

	// Test unhandled key
	t.Run("Unhandled key", func(t *testing.T) {
		ctx := &types.HandlerContext{
			Key:       tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}},
			ViewState: types.DetailsView,
			Services:  types.ServiceContainer{},
		}

		result, err := service.HandleKeyPress(ctx)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if result.Handled {
			t.Error("Expected key to not be handled")
		}
	})
}

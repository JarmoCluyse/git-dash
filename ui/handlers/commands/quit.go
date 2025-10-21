package commands

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// QuitAction implements the global quit action.
type QuitAction struct{}

// NewQuitAction creates a new quit action.
func NewQuitAction() types.GlobalAction {
	return &QuitAction{}
}

// Name returns the name of this action.
func (q *QuitAction) Name() string {
	return "quit"
}

// Description returns a description of this action.
func (q *QuitAction) Description() string {
	return "quit application"
}

// CanExecute checks if the quit action can be executed.
func (q *QuitAction) CanExecute(ctx *types.HandlerContext) bool {
	// Quit can always be executed
	return true
}

// Execute performs the quit action.
func (q *QuitAction) Execute(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	return &types.HandlerResult{
		Model:   nil, // Will be updated when we integrate
		Command: tea.Quit,
		Handled: true,
		Error:   nil,
	}, nil
}

// KeyBindings returns the key combinations that trigger this action.
func (q *QuitAction) KeyBindings() []string {
	return []string{"q", "ctrl+c"}
}

// IsGlobal always returns true for global actions.
func (q *QuitAction) IsGlobal() bool {
	return true
}

package commands

import (
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// HelpToggleAction implements the global help toggle action.
type HelpToggleAction struct{}

// NewHelpToggleAction creates a new help toggle action.
func NewHelpToggleAction() types.GlobalAction {
	return &HelpToggleAction{}
}

// Name returns the name of this action.
func (h *HelpToggleAction) Name() string {
	return "help_toggle"
}

// Description returns a description of this action.
func (h *HelpToggleAction) Description() string {
	return "toggle help modal"
}

// CanExecute checks if the help toggle action can be executed.
func (h *HelpToggleAction) CanExecute(ctx *types.HandlerContext) bool {
	// Help toggle can always be executed
	return true
}

// Execute performs the help toggle action.
func (h *HelpToggleAction) Execute(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	// We'll need to return a special result that the UI layer can interpret
	// For now, return a result that indicates help should be toggled
	return &types.HandlerResult{
		Model:   "toggle_help", // Special marker for UI layer
		Command: nil,
		Handled: true,
		Error:   nil,
	}, nil
}

// KeyBindings returns the key combinations that trigger this action.
func (h *HelpToggleAction) KeyBindings() []string {
	return []string{"?"}
}

// IsGlobal always returns true for global actions.
func (h *HelpToggleAction) IsGlobal() bool {
	return true
}

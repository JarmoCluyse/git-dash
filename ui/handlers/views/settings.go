package views

import (
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// SettingsViewHandler handles keys when in the settings view.
type SettingsViewHandler struct{}

// NewSettingsViewHandler creates a new settings view handler.
func NewSettingsViewHandler() types.ViewHandler {
	return &SettingsViewHandler{}
}

// HandleKey processes key events for the settings view.
func (s *SettingsViewHandler) HandleKey(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	switch ctx.Key.String() {
	case "ctrl+c", "esc":
		return &types.HandlerResult{
			Model:   "exit_settings",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "up", "k":
		return &types.HandlerResult{
			Model:   "settings_cursor_up",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "down", "j":
		return &types.HandlerResult{
			Model:   "settings_cursor_down",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "enter":
		return &types.HandlerResult{
			Model:   "settings_enter",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "left", "h":
		return &types.HandlerResult{
			Model:   "settings_nav_left",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "right", "l":
		return &types.HandlerResult{
			Model:   "settings_nav_right",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
		// Let the fallback handler deal with complex settings operations for now
		// like edit modes, paste modes, etc.
	}

	return types.NewUnhandledResult(), nil
}

// GetCommands returns available commands for settings view.
func (s *SettingsViewHandler) GetCommands() []types.Command {
	return []types.Command{} // Will be populated with actual commands later
}

// CanHandle determines if this handler can handle the given view state.
func (s *SettingsViewHandler) CanHandle(viewState types.ViewState) bool {
	return viewState == types.SettingsView
}

// ViewState returns the view state this handler is responsible for.
func (s *SettingsViewHandler) ViewState() types.ViewState {
	return types.SettingsView
}

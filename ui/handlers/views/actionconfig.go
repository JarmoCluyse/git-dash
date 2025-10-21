package views

import (
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// ActionConfigViewHandler handles keys when in the action configuration view.
type ActionConfigViewHandler struct{}

// NewActionConfigViewHandler creates a new action config view handler.
func NewActionConfigViewHandler() types.ViewHandler {
	return &ActionConfigViewHandler{}
}

// HandleKey processes key events for the action config view.
func (a *ActionConfigViewHandler) HandleKey(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	switch ctx.Key.String() {
	case "ctrl+c", "esc":
		return &types.HandlerResult{
			Model:   "return_to_settings",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "up", "k":
		return &types.HandlerResult{
			Model:   "action_config_cursor_up",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "down", "j":
		return &types.HandlerResult{
			Model:   "action_config_cursor_down",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "enter", "e":
		return &types.HandlerResult{
			Model:   "action_config_edit",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "a":
		return &types.HandlerResult{
			Model:   "action_config_add",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "d":
		return &types.HandlerResult{
			Model:   "action_config_delete",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	}

	return types.NewUnhandledResult(), nil
}

// GetCommands returns available commands for action config view.
func (a *ActionConfigViewHandler) GetCommands() []types.Command {
	return []types.Command{} // Will be populated with actual commands later
}

// CanHandle determines if this handler can handle the given view state.
func (a *ActionConfigViewHandler) CanHandle(viewState types.ViewState) bool {
	return viewState == types.ActionConfigView
}

// ViewState returns the view state this handler is responsible for.
func (a *ActionConfigViewHandler) ViewState() types.ViewState {
	return types.ActionConfigView
}

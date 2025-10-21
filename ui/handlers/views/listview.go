package views

import (
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// ListViewHandler handles keys when in the main repository list view.
type ListViewHandler struct{}

// NewListViewHandler creates a new list view handler.
func NewListViewHandler() types.ViewHandler {
	return &ListViewHandler{}
}

// HandleKey processes key events for the list view.
func (l *ListViewHandler) HandleKey(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	switch ctx.Key.String() {
	case "up", "k":
		return &types.HandlerResult{
			Model:   "move_cursor_up",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "down", "j":
		return &types.HandlerResult{
			Model:   "move_cursor_down",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "enter":
		return &types.HandlerResult{
			Model:   "enter_details",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "s":
		return &types.HandlerResult{
			Model:   "enter_settings",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "w":
		return &types.HandlerResult{
			Model:   "discover_worktrees",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "r":
		return &types.HandlerResult{
			Model:   "refresh_repositories",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	case "e":
		return &types.HandlerResult{
			Model:   "open_file_manager",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	}

	// Let unhandled keys fall through for configurable actions and other fallbacks
	return types.NewUnhandledResult(), nil
}

// GetCommands returns available commands for list view.
func (l *ListViewHandler) GetCommands() []types.Command {
	return []types.Command{} // Will be populated with actual commands later
}

// CanHandle determines if this handler can handle the given view state.
func (l *ListViewHandler) CanHandle(viewState types.ViewState) bool {
	return viewState == types.ListView
}

// ViewState returns the view state this handler is responsible for.
func (l *ListViewHandler) ViewState() types.ViewState {
	return types.ListView
}

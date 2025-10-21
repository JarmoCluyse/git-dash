package views

import (
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// DetailsHandler handles keys when viewing repository details.
type DetailsHandler struct{}

// NewDetailsHandler creates a new details handler.
func NewDetailsHandler() types.ViewHandler {
	return &DetailsHandler{}
}

// HandleKey processes key events for the details view.
func (h *DetailsHandler) HandleKey(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	switch ctx.Key.String() {
	case "esc", "b":
		// Go back to list view
		return &types.HandlerResult{
			Model:   "return_to_list",
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	}

	// Details view doesn't handle other keys, let global actions handle q and ?
	return types.NewUnhandledResult(), nil
}

// GetCommands returns available commands for details view.
func (h *DetailsHandler) GetCommands() []types.Command {
	return []types.Command{} // Will be populated with actual commands later
}

// CanHandle determines if this handler can handle the given view state.
func (h *DetailsHandler) CanHandle(viewState types.ViewState) bool {
	return viewState == types.DetailsView
}

// ViewState returns the view state this handler is responsible for.
func (h *DetailsHandler) ViewState() types.ViewState {
	return types.DetailsView
}

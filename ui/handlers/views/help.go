package views

import (
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// HelpHandler handles keys when the help modal is displayed.
type HelpHandler struct{}

// NewHelpHandler creates a new help handler.
func NewHelpHandler() types.ViewHandler {
	return &HelpHandler{}
}

// HandleKey processes key events for the help modal.
func (h *HelpHandler) HandleKey(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	switch ctx.Key.String() {
	case "?", "esc":
		// Close help modal by returning special marker
		return &types.HandlerResult{
			Model:   "close_help", // Special marker for UI layer
			Command: nil,
			Handled: true,
			Error:   nil,
		}, nil
	}

	// For help modal, we don't handle any other keys
	return types.NewUnhandledResult(), nil
}

// GetCommands returns available commands for help modal.
func (h *HelpHandler) GetCommands() []types.Command {
	return []types.Command{} // Help modal typically doesn't have commands
}

// CanHandle determines if this handler can handle the given view state.
func (h *HelpHandler) CanHandle(viewState types.ViewState) bool {
	return viewState == types.HelpModal
}

// ViewState returns the view state this handler is responsible for.
func (h *HelpHandler) ViewState() types.ViewState {
	return types.HelpModal
}

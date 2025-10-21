package types

// ViewHandler handles key events for a specific view state.
type ViewHandler interface {
	// HandleKey processes a key event for this view and returns the result.
	HandleKey(ctx *HandlerContext) (*HandlerResult, error)

	// GetCommands returns the list of commands available in this view.
	GetCommands() []Command

	// CanHandle returns true if this handler can handle the given view state.
	CanHandle(viewState ViewState) bool

	// ViewState returns the view state this handler is responsible for.
	ViewState() ViewState
}

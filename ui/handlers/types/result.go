package types

import (
	"github.com/charmbracelet/bubbletea"
)

// HandlerResult represents the result of handling a key event.
type HandlerResult struct {
	Model   interface{} // Will be ui.Model, but avoiding circular import
	Command tea.Cmd
	Handled bool
	Error   error
}

// NewHandlerResult creates a new handler result.
func NewHandlerResult(model interface{}, cmd tea.Cmd) *HandlerResult {
	return &HandlerResult{
		Model:   model,
		Command: cmd,
		Handled: true,
		Error:   nil,
	}
}

// NewHandlerError creates a handler result with an error.
func NewHandlerError(err error) *HandlerResult {
	return &HandlerResult{
		Model:   nil,
		Command: nil,
		Handled: false,
		Error:   err,
	}
}

// NewUnhandledResult creates a result indicating the key was not handled.
func NewUnhandledResult() *HandlerResult {
	return &HandlerResult{
		Model:   nil,
		Command: nil,
		Handled: false,
		Error:   nil,
	}
}

package handlers

import (
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// Service defines the interface for input handling operations.
type Service interface {
	// Key handling
	HandleKeyPress(ctx *types.HandlerContext) (*types.HandlerResult, error)

	// Command registration and execution
	RegisterCommand(viewState types.ViewState, cmd types.Command)
	GetAvailableCommands(viewState types.ViewState) []types.Command
	ExecuteCommand(name string, ctx *types.HandlerContext) (*types.HandlerResult, error)

	// Handler management
	RegisterViewHandler(viewState types.ViewState, handler types.ViewHandler)
	GetViewHandler(viewState types.ViewState) types.ViewHandler

	// Global actions
	RegisterGlobalAction(key string, action types.GlobalAction)
	HandleGlobalAction(key string, ctx *types.HandlerContext) (*types.HandlerResult, error)
}

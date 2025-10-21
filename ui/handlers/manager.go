package handlers

import (
	"fmt"

	"github.com/jarmocluyse/git-dash/ui/handlers/types"
)

// Manager implements the Service interface for input handling operations.
type Manager struct {
	// View-specific handlers
	viewHandlers map[types.ViewState]types.ViewHandler

	// Commands organized by view state
	viewCommands map[types.ViewState]map[string]types.Command

	// Global actions that work across all views
	globalActions map[string]types.GlobalAction
}

// NewManager creates a new handler service manager.
func NewManager() Service {
	return &Manager{
		viewHandlers:  make(map[types.ViewState]types.ViewHandler),
		viewCommands:  make(map[types.ViewState]map[string]types.Command),
		globalActions: make(map[string]types.GlobalAction),
	}
}

// HandleKeyPress processes a key press event based on the current view state.
func (m *Manager) HandleKeyPress(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	// First check for global actions (e.g., quit, help)
	if result, err := m.tryGlobalAction(ctx); result != nil || err != nil {
		return result, err
	}

	// Get the appropriate view handler
	handler := m.GetViewHandler(ctx.ViewState)
	if handler == nil {
		return types.NewUnhandledResult(), nil
	}

	// Let the view handler process the key
	return handler.HandleKey(ctx)
}

// RegisterCommand registers a command for a specific view state.
func (m *Manager) RegisterCommand(viewState types.ViewState, cmd types.Command) {
	if m.viewCommands[viewState] == nil {
		m.viewCommands[viewState] = make(map[string]types.Command)
	}
	m.viewCommands[viewState][cmd.Name()] = cmd
}

// GetAvailableCommands returns all commands available for a view state.
func (m *Manager) GetAvailableCommands(viewState types.ViewState) []types.Command {
	commands := m.viewCommands[viewState]
	if commands == nil {
		return []types.Command{}
	}

	result := make([]types.Command, 0, len(commands))
	for _, cmd := range commands {
		result = append(result, cmd)
	}
	return result
}

// ExecuteCommand executes a named command in the given context.
func (m *Manager) ExecuteCommand(name string, ctx *types.HandlerContext) (*types.HandlerResult, error) {
	commands := m.viewCommands[ctx.ViewState]
	if commands == nil {
		return nil, fmt.Errorf("no commands registered for view state %v", ctx.ViewState)
	}

	cmd, exists := commands[name]
	if !exists {
		return nil, fmt.Errorf("command '%s' not found for view state %v", name, ctx.ViewState)
	}

	if !cmd.CanExecute(ctx) {
		return nil, fmt.Errorf("command '%s' cannot be executed in current context", name)
	}

	return cmd.Execute(ctx)
}

// RegisterViewHandler registers a handler for a specific view state.
func (m *Manager) RegisterViewHandler(viewState types.ViewState, handler types.ViewHandler) {
	m.viewHandlers[viewState] = handler
}

// GetViewHandler returns the handler for a specific view state.
func (m *Manager) GetViewHandler(viewState types.ViewState) types.ViewHandler {
	return m.viewHandlers[viewState]
}

// RegisterGlobalAction registers a global action that works across all views.
func (m *Manager) RegisterGlobalAction(key string, action types.GlobalAction) {
	m.globalActions[key] = action
}

// HandleGlobalAction executes a global action by key.
func (m *Manager) HandleGlobalAction(key string, ctx *types.HandlerContext) (*types.HandlerResult, error) {
	action, exists := m.globalActions[key]
	if !exists {
		return nil, fmt.Errorf("global action for key '%s' not found", key)
	}

	if !action.CanExecute(ctx) {
		return nil, fmt.Errorf("global action for key '%s' cannot be executed in current context", key)
	}

	return action.Execute(ctx)
}

// tryGlobalAction attempts to handle a key press as a global action.
func (m *Manager) tryGlobalAction(ctx *types.HandlerContext) (*types.HandlerResult, error) {
	keyStr := ctx.Key.String()
	action, exists := m.globalActions[keyStr]
	if !exists {
		return nil, nil
	}

	if !action.CanExecute(ctx) {
		return nil, nil
	}

	return action.Execute(ctx)
}

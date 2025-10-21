package types

// Command represents an action that can be executed by a handler.
type Command interface {
	// Name returns the unique name of this command.
	Name() string

	// Description returns a human-readable description of what this command does.
	Description() string

	// Execute performs the command and returns the result.
	Execute(ctx *HandlerContext) (*HandlerResult, error)

	// CanExecute returns true if this command can be executed in the current context.
	CanExecute(ctx *HandlerContext) bool

	// KeyBindings returns the key combinations that trigger this command.
	KeyBindings() []string
}

// GlobalAction represents a global action that can be triggered from any view.
type GlobalAction interface {
	Command

	// IsGlobal always returns true for global actions.
	IsGlobal() bool
}

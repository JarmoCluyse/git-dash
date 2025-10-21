package types

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/internal/config"
	"github.com/jarmocluyse/git-dash/internal/repomanager"
	"github.com/jarmocluyse/git-dash/internal/theme"
	"github.com/jarmocluyse/git-dash/ui/size"
)

// HandlerContext provides the context needed for handling key events.
type HandlerContext struct {
	Key       tea.KeyMsg
	ViewState ViewState
	Services  ServiceContainer
}

// ServiceContainer holds references to all the services needed by handlers.
type ServiceContainer struct {
	Config      config.ConfigService
	Theme       theme.Service
	Size        size.Service
	RepoManager *repomanager.RepoManager
}

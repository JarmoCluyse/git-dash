package handlers

import (
	"github.com/jarmocluyse/git-dash/internal/config"
	"github.com/jarmocluyse/git-dash/internal/repomanager"
	"github.com/jarmocluyse/git-dash/internal/theme"
	"github.com/jarmocluyse/git-dash/ui/handlers/commands"
	"github.com/jarmocluyse/git-dash/ui/handlers/types"
	"github.com/jarmocluyse/git-dash/ui/handlers/views"
	"github.com/jarmocluyse/git-dash/ui/size"
)

// Factory helps create and configure the handler service with all handlers and commands.
type Factory struct {
	configService config.ConfigService
	themeService  theme.Service
	sizeService   size.Service
	repoManager   *repomanager.RepoManager
}

// NewFactory creates a new handler service factory.
func NewFactory(
	configService config.ConfigService,
	themeService theme.Service,
	sizeService size.Service,
	repoManager *repomanager.RepoManager,
) *Factory {
	return &Factory{
		configService: configService,
		themeService:  themeService,
		sizeService:   sizeService,
		repoManager:   repoManager,
	}
}

// CreateHandlerService creates a fully configured handler service with all handlers and commands registered.
func (f *Factory) CreateHandlerService() Service {
	service := NewManager()

	// Register global actions
	f.registerGlobalActions(service)

	// Register view handlers
	f.registerViewHandlers(service)

	return service
}

// registerGlobalActions registers all global actions that work across views.
func (f *Factory) registerGlobalActions(service Service) {
	// Quit action
	quitAction := commands.NewQuitAction()
	for _, key := range quitAction.KeyBindings() {
		service.RegisterGlobalAction(key, quitAction)
	}

	// Help toggle action
	helpAction := commands.NewHelpToggleAction()
	for _, key := range helpAction.KeyBindings() {
		service.RegisterGlobalAction(key, helpAction)
	}
}

// registerViewHandlers registers all view-specific handlers.
func (f *Factory) registerViewHandlers(service Service) {
	// Help modal handler
	helpHandler := views.NewHelpHandler()
	service.RegisterViewHandler(helpHandler.ViewState(), helpHandler)

	// Details view handler
	detailsHandler := views.NewDetailsHandler()
	service.RegisterViewHandler(detailsHandler.ViewState(), detailsHandler)

	// List view handler
	listHandler := views.NewListViewHandler()
	service.RegisterViewHandler(listHandler.ViewState(), listHandler)

	// Settings view handler
	settingsHandler := views.NewSettingsViewHandler()
	service.RegisterViewHandler(settingsHandler.ViewState(), settingsHandler)

	// Action config view handler
	actionConfigHandler := views.NewActionConfigViewHandler()
	service.RegisterViewHandler(actionConfigHandler.ViewState(), actionConfigHandler)
}

// CreateServiceContainer creates a service container with all dependencies.
func (f *Factory) CreateServiceContainer() types.ServiceContainer {
	return types.ServiceContainer{
		Config:      f.configService,
		Theme:       f.themeService,
		Size:        f.sizeService,
		RepoManager: f.repoManager,
	}
}

package ui

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/internal/config"
	"github.com/jarmocluyse/git-dash/internal/repomanager"
	"github.com/jarmocluyse/git-dash/internal/theme"
	"github.com/jarmocluyse/git-dash/ui/handlers"
	"github.com/jarmocluyse/git-dash/ui/size"
	"github.com/jarmocluyse/git-dash/ui/types"
)

// ModelFactory handles creation and initialization of UI models.
type ModelFactory struct{}

// NewModelFactory creates a new model factory instance.
func NewModelFactory() *ModelFactory {
	return &ModelFactory{}
}

// CreateInitialModel creates and initializes the main application model.
func (f *ModelFactory) CreateInitialModel(configService config.ConfigService, repoManager *repomanager.RepoManager, themeService theme.Service) Model {
	config := f.loadConfiguration(configService)
	sizeService := size.NewService()

	// Create handler service factory
	handlerFactory := handlers.NewFactory(configService, themeService, sizeService, repoManager)
	handlerService := handlerFactory.CreateHandlerService()

	return Model{
		ConfigService:    configService,
		RepoManager:      repoManager,
		ThemeService:     themeService,
		SizeService:      sizeService,
		Config:           config,
		State:            ListView,
		Cursor:           0,
		ScrollOffset:     0,
		InputField:       "",
		InputPrompt:      "",
		ShowHelpModal:    false,
		Err:              nil,
		CachedNavItems:   []types.NavigableItem{},
		NavItemsNeedSync: true,

		// Action configuration
		ActionConfigCursor:   0,
		ActionConfigEditMode: false,
		ActionConfigFieldIdx: 0,
		ActionConfigAction:   nil,
		ActionConfigIsNew:    false,

		// Settings
		SettingsSection: "repositories", // Default to repositories section
		SettingsCursor:  0,

		// Action editing
		ActionEditMode:      false,
		ActionEditValue:     "",
		ActionEditFieldType: "",
		ActionEditItemIndex: 0,

		// Theme editing
		ThemeEditMode:      false,
		ThemeEditValue:     "",
		ThemeEditItemIndex: 0,

		// Repository management
		RepoActiveSection: "list", // Default to list
		RepoExplorer:      nil,    // Will be initialized when needed
		RepoPasteMode:     false,
		RepoPasteValue:    "",

		// Initialize handler instances
		HandlerService: handlerService,
	}
}

// InitializeModel initializes the Model and returns commands to run on startup.
func (f *ModelFactory) InitializeModel(m Model) tea.Cmd {
	return m.updateRepositoryStatuses()
}

// loadConfiguration loads the application configuration or returns default config.
func (f *ModelFactory) loadConfiguration(configService config.ConfigService) *config.Config {
	cfg, err := configService.Load(theme.Default(), theme.MergeWithDefault)
	if err != nil {
		return &config.Config{RepositoryPaths: []string{}}
	}
	return cfg
}

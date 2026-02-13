package ui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/internal/config"
	"github.com/jarmocluyse/git-dash/internal/git"
	"github.com/jarmocluyse/git-dash/internal/project"
)

// Model is the main Bubbletea model for the application
type Model struct {
	gitExecutor git.GitExecutor
	config      *config.Config
	list        list.Model
	repos       []*project.Repository
	width       int
	height      int
	loading     bool
	err         error
	ready       bool
}

// New creates a new Model instance
// This is the public constructor called from main
func New(executor git.GitExecutor, cfg *config.Config) Model {
	return Model{
		gitExecutor: executor,
		config:      cfg,
		loading:     true,
		ready:       false,
	}
}

// Init implements tea.Model
// Returns initial command to load repositories
func (m Model) Init() tea.Cmd {
	// Start by loading repositories from config
	return loadRepositoriesCmd(m.gitExecutor, m.config)
}

// Update implements tea.Model
// Routes messages to appropriate handlers
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return handleResize(m, msg)

	case tea.KeyMsg:
		return handleKeyPress(m, msg)

	case repoLoadedMsg:
		return handleReposLoaded(m, msg)

	case refreshCompleteMsg:
		return handleRefreshComplete(m, msg)

	case tickMsg:
		return handleRefreshTick(m, msg)

	case errMsg:
		return handleError(m, msg)
	}

	// Delegate to list for list-specific updates
	if m.ready {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	return m, nil
}

// View implements tea.Model
// Routes to appropriate renderer based on state
func (m Model) View() string {
	if m.err != nil {
		return renderError(m)
	}

	if m.loading && !m.ready {
		return renderLoading(m)
	}

	if m.ready {
		return renderList(m)
	}

	return ""
}

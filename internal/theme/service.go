package theme

import (
	"github.com/jarmocluyse/git-dash/internal/theme/types"
)

// Service defines the interface for theme management operations.
type Service interface {
	// Theme Loading and Access
	LoadTheme(configTheme *types.Theme) (*types.Theme, error)
	GetTheme() *types.Theme
	RefreshTheme(configTheme *types.Theme) error

	// Theme Configuration
	GetDefaultTheme() types.Theme
	MergeWithDefault(userTheme types.Theme) types.Theme
}

// Manager implements the theme service interface.
type Manager struct {
	currentTheme *types.Theme
}

// NewManager creates a new theme manager instance.
func NewManager() *Manager {
	return &Manager{}
}

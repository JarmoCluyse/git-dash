package theme

import "github.com/jarmocluyse/git-dash/internal/theme/types"

// LoadTheme loads the theme from configuration, merging with defaults.
func (m *Manager) LoadTheme(configTheme *types.Theme) (*types.Theme, error) {
	var currentTheme types.Theme

	if configTheme != nil {
		// Merge user theme with defaults
		currentTheme = MergeWithDefault(*configTheme)
	} else {
		// Use default theme
		currentTheme = Default()
	}

	m.currentTheme = &currentTheme
	return &currentTheme, nil
}

// GetTheme returns the current theme, loading it if necessary.
func (m *Manager) GetTheme() *types.Theme {
	if m.currentTheme == nil {
		// Fallback to default if not loaded
		defaultTheme := Default()
		m.currentTheme = &defaultTheme
	}
	return m.currentTheme
}

// RefreshTheme reloads the theme from configuration.
func (m *Manager) RefreshTheme(configTheme *types.Theme) error {
	_, err := m.LoadTheme(configTheme)
	return err
}

// GetDefaultTheme returns the default theme configuration.
func (m *Manager) GetDefaultTheme() types.Theme {
	return Default()
}

// MergeWithDefault merges a user theme with the default theme.
func (m *Manager) MergeWithDefault(userTheme types.Theme) types.Theme {
	return MergeWithDefault(userTheme)
}

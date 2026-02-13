package ui

import (
	"time"

	"github.com/jarmocluyse/git-dash/internal/project"
)

// Message types for the Bubbletea update cycle

// repoLoadedMsg is sent when repositories are loaded from config
type repoLoadedMsg struct {
	repos []*project.Repository
	err   error
}

// refreshCompleteMsg is sent when all status refreshes are complete
type refreshCompleteMsg struct{}

// tickMsg is sent by the refresh timer
type tickMsg time.Time

// errMsg is sent when an error occurs
type errMsg struct {
	err error
}

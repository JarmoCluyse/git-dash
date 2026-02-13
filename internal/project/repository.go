package project

import (
	"fmt"
	"path/filepath"

	"github.com/jarmocluyse/git-dash/internal/git"
)

// Repository represents a git repository (bare or normal)
type Repository struct {
	Path      string
	IsBare    bool
	Status    *git.Status
	Worktrees []*Worktree
	Error     error
}

// GetStatusType determines the overall status for display priority
// Priority: Error > Conflict > Dirty > Ahead > Clean
func (r *Repository) GetStatusType() StatusType {
	if r.Error != nil {
		return StatusError
	}

	if r.IsBare {
		// Bare repos don't have status themselves
		// Could aggregate from worktrees, but for now just return clean
		return StatusClean
	}

	if r.Status == nil {
		return StatusClean
	}

	// Priority order for status determination
	if r.Status.HasConflicts() {
		return StatusConflict
	}

	if r.Status.HasChanges() {
		return StatusDirty
	}

	if r.Status.IsAhead() {
		return StatusAhead
	}

	return StatusClean
}

// GetStatusIcon returns an icon representing the status
func (r *Repository) GetStatusIcon() string {
	statusType := r.GetStatusType()
	return getIconForStatusType(statusType)
}

// GetStatusText returns formatted status text (e.g., "●3 ↑5")
func (r *Repository) GetStatusText() string {
	if r.Error != nil {
		return ""
	}

	if r.IsBare {
		return "" // Bare repos don't show status
	}

	if r.Status == nil {
		return ""
	}

	return formatStatusCounts(r.Status)
}

// DisplayName returns the display name for the repository
func (r *Repository) DisplayName() string {
	return filepath.Base(r.Path)
}

// DisplayPath returns the path formatted for display
func (r *Repository) DisplayPath() string {
	return r.Path
}

// GetRepoIcon returns an icon for the repository type
func (r *Repository) GetRepoIcon() string {
	if r.IsBare {
		return ""
	}
	return ""
}

// GetErrorMessage returns a formatted error message
func (r *Repository) GetErrorMessage() string {
	if r.Error != nil {
		return fmt.Sprintf(" %s", r.Error.Error())
	}
	return ""
}

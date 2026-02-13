package project

import (
	"path/filepath"

	"github.com/jarmocluyse/git-dash/internal/git"
)

// Worktree represents a git worktree
type Worktree struct {
	Path       string
	Branch     string
	ParentRepo *Repository
	Status     *git.Status
}

// GetStatusType determines the overall status for display priority
func (w *Worktree) GetStatusType() StatusType {
	if w.Status == nil {
		return StatusClean
	}

	// Priority order for status determination
	if w.Status.HasConflicts() {
		return StatusConflict
	}

	if w.Status.HasChanges() {
		return StatusDirty
	}

	if w.Status.IsAhead() {
		return StatusAhead
	}

	return StatusClean
}

// GetStatusIcon returns an icon representing the status
func (w *Worktree) GetStatusIcon() string {
	statusType := w.GetStatusType()
	return getIconForStatusType(statusType)
}

// GetStatusText returns formatted status text (e.g., "●3 ↑5")
func (w *Worktree) GetStatusText() string {
	if w.Status == nil {
		return ""
	}

	return formatStatusCounts(w.Status)
}

// DisplayName returns the branch name for display
func (w *Worktree) DisplayName() string {
	if w.Branch != "" {
		return w.Branch
	}
	return filepath.Base(w.Path)
}

// GetWorktreeName returns the worktree directory name
func (w *Worktree) GetWorktreeName() string {
	return filepath.Base(w.Path)
}

// GetBranchName returns the branch name
func (w *Worktree) GetBranchName() string {
	return w.Branch
}

// DisplayPath returns the path formatted for display
func (w *Worktree) DisplayPath() string {
	return w.Path
}

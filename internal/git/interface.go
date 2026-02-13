package git

//go:generate go run go.uber.org/mock/mockgen -source=interface.go -destination=mock_executor.go -package=git

// GitExecutor is the interface for all git operations
// This abstraction allows for easy testing with mocks
type GitExecutor interface {
	// IsRepository checks if the given path is a git repository
	IsRepository(path string) (bool, error)

	// IsBareRepository checks if the given path is a bare git repository
	IsBareRepository(path string) (bool, error)

	// ListWorktrees returns all worktrees for a bare repository
	ListWorktrees(path string) ([]WorktreeInfo, error)

	// GetStatus returns the current status of a repository or worktree
	GetStatus(path string) (*Status, error)
}

// WorktreeInfo contains information about a git worktree
type WorktreeInfo struct {
	Path   string // Absolute path to the worktree
	Branch string // Branch name
	IsMain bool   // True if this is the main worktree
}

// Status represents the git status of a repository or worktree
type Status struct {
	// Branch info
	Branch string // Current branch name

	// File counts
	Untracked int // Number of untracked files
	Modified  int // Number of modified files
	Staged    int // Number of staged files

	// Commit status
	Unpushed  int  // Number of commits ahead of upstream
	Behind    int  // Number of commits behind upstream
	Conflicts int  // Number of files with conflicts
	HasStash  bool // True if stashes exist
}

// IsClean returns true if the repository has no changes
func (s *Status) IsClean() bool {
	return s.Untracked == 0 &&
		s.Modified == 0 &&
		s.Staged == 0 &&
		s.Unpushed == 0 &&
		s.Conflicts == 0
}

// HasChanges returns true if there are uncommitted changes
func (s *Status) HasChanges() bool {
	return s.Modified > 0 || s.Staged > 0 || s.Untracked > 0
}

// HasConflicts returns true if there are merge conflicts
func (s *Status) HasConflicts() bool {
	return s.Conflicts > 0
}

// IsAhead returns true if there are unpushed commits
func (s *Status) IsAhead() bool {
	return s.Unpushed > 0
}

// IsBehind returns true if local is behind remote
func (s *Status) IsBehind() bool {
	return s.Behind > 0
}

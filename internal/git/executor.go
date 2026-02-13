package git

import "fmt"

// IsRepository checks if the given path is a git repository
// This is the public orchestrator that tries multiple detection strategies
func (e *CommandExecutor) IsRepository(path string) (bool, error) {
	if err := e.validatePath(path); err != nil {
		return false, nil // Invalid path is not a repo, not an error
	}

	// Strategy 1: Check for .git directory
	if e.hasGitDirectory(path) {
		return true, nil
	}

	// Strategy 2: Check if it's a bare repository
	if isBare, _ := e.IsBareRepository(path); isBare {
		return true, nil
	}

	// Strategy 3: Try running a git command
	if e.canRunGitCommand(path) {
		return true, nil
	}

	return false, nil
}

// IsBareRepository checks if the given path is a bare git repository
// This is the public orchestrator for bare repo detection
func (e *CommandExecutor) IsBareRepository(path string) (bool, error) {
	if err := e.validatePath(path); err != nil {
		return false, err
	}

	output, err := e.runGitCommand(path, "rev-parse", "--is-bare-repository")
	if err != nil {
		return false, nil // Not an error if command fails, just not bare
	}

	return e.parseBooleanOutput(output), nil
}

// ListWorktrees returns all worktrees for a repository
// This is the public orchestrator for worktree enumeration
func (e *CommandExecutor) ListWorktrees(path string) ([]WorktreeInfo, error) {
	if err := e.validatePath(path); err != nil {
		return nil, err
	}

	output, err := e.runGitCommand(path, "worktree", "list", "--porcelain")
	if err != nil {
		// Not having worktrees is not an error
		return []WorktreeInfo{}, nil
	}

	return e.parseWorktreeOutput(output), nil
}

// GetStatus returns the current status of a repository or worktree
// This is the public orchestrator that coordinates multiple git commands
func (e *CommandExecutor) GetStatus(path string) (*Status, error) {
	if err := e.validatePath(path); err != nil {
		return nil, err
	}

	status := &Status{}

	// Get file status (modified, staged, untracked, conflicts)
	porcelainOutput, err := e.runGitCommand(path, "status", "--porcelain=v2", "--branch")
	if err != nil {
		return nil, fmt.Errorf("get status: %w", err)
	}
	e.parseStatusOutput(porcelainOutput, status)

	// Get ahead/behind counts (best effort - no upstream is okay)
	aheadBehindOutput, err := e.runGitCommand(path, "rev-list", "--left-right", "--count", "@{u}...HEAD")
	if err == nil {
		e.parseAheadBehind(aheadBehindOutput, status)
	}

	// Check for stashes (best effort)
	stashOutput, err := e.runGitCommand(path, "stash", "list")
	if err == nil {
		status.HasStash = len(stashOutput) > 0
	}

	return status, nil
}

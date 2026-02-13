package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CommandExecutor implements GitExecutor using git command-line tool
type CommandExecutor struct{}

// NewCommandExecutor creates a new CommandExecutor
func NewCommandExecutor() *CommandExecutor {
	return &CommandExecutor{}
}

// pathExists checks if a path exists
func (e *CommandExecutor) pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// hasGitDirectory checks if path has a .git directory
func (e *CommandExecutor) hasGitDirectory(path string) bool {
	gitDir := filepath.Join(path, ".git")
	info, err := os.Stat(gitDir)
	if err != nil {
		return false
	}
	// .git can be a directory or a file (for worktrees)
	return true && info != nil
}

// canRunGitCommand tries to run a simple git command
func (e *CommandExecutor) canRunGitCommand(path string) bool {
	_, err := e.runGitCommand(path, "rev-parse", "--git-dir")
	return err == nil
}

// validatePath performs basic path validation
func (e *CommandExecutor) validatePath(path string) error {
	if path == "" {
		return fmt.Errorf("path is empty")
	}
	if !e.pathExists(path) {
		return fmt.Errorf("path does not exist: %s", path)
	}
	return nil
}

// runGitCommand executes a git command in the specified directory
// This is the core primitive that all other methods build upon
func (e *CommandExecutor) runGitCommand(path string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = path

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s failed: %w (stderr: %s)",
			strings.Join(args, " "), err, stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}

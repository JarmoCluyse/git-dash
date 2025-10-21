package ui

import (
	"os/exec"
	"runtime"

	"github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/internal/logging"
)

// openInFileManager opens the selected repository path in the system file manager
func (m Model) openInFileManager() (Model, tea.Cmd) {
	navigableItems := m.getNavigableItems()
	if m.Cursor >= len(navigableItems) {
		return m, nil
	}

	selectedItem := navigableItems[m.Cursor]
	if selectedItem.Type != "repository" && selectedItem.Type != "worktree" {
		return m, nil
	}

	var path string
	if selectedItem.Type == "repository" && selectedItem.Repository != nil {
		path = selectedItem.Repository.Path
	} else if selectedItem.Type == "worktree" && selectedItem.WorktreeInfo != nil {
		path = selectedItem.WorktreeInfo.Path
	} else {
		return m, nil
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default: // linux and others
		cmd = exec.Command("sh", "-c", "nohup xdg-open '"+path+"' > /dev/null 2>&1 &")
	}

	// Execute in background
	go func() {
		if err := cmd.Run(); err != nil {
			logging.Get().Error("failed to open file manager", "error", err, "path", path)
		}
	}()

	return m, nil
}

// discoverWorktrees initiates worktree discovery (placeholder implementation)
func (m Model) discoverWorktrees() (Model, tea.Cmd) {
	// Implementation would go here - placeholder for now
	return m, nil
}

// executeConfiguredAction executes a configured action based on key binding
// Returns (model, command, handled) where handled indicates if an action was found
func (m Model) executeConfiguredAction(keyStr string) (Model, tea.Cmd, bool) {
	// Check for configurable actions
	if action := m.Config.Keybindings.FindActionByKey(keyStr); action != nil {
		navigableItems := m.getNavigableItems()
		if m.Cursor >= len(navigableItems) {
			return m, nil, true
		}

		selectedItem := navigableItems[m.Cursor]
		var targetPath string

		if selectedItem.Type == "worktree" {
			targetPath = selectedItem.WorktreeInfo.Path
		} else if selectedItem.Type == "repository" {
			targetPath = selectedItem.Repository.Path
		} else {
			return m, nil, true
		}

		// Use the configured action
		cmd := action.ExecuteOpenAction(targetPath)

		return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
			if err != nil {
				logging.Get().Error("failed to run configured action",
					"error", err,
					"path", targetPath,
					"action", action.Name,
					"key", action.Key)
			}
			return nil
		}), true
	}
	return m, nil, false
}

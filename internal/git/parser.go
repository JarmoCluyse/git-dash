package git

import (
	"strconv"
	"strings"
)

// parseBooleanOutput parses "true" or "false" from git output
func (e *CommandExecutor) parseBooleanOutput(output string) bool {
	return strings.ToLower(strings.TrimSpace(output)) == "true"
}

// parseWorktreeOutput parses the output of `git worktree list --porcelain`
func (e *CommandExecutor) parseWorktreeOutput(output string) []WorktreeInfo {
	if output == "" {
		return []WorktreeInfo{}
	}

	worktrees := []WorktreeInfo{}
	lines := strings.Split(output, "\n")

	var current WorktreeInfo
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			// Empty line marks end of worktree entry
			if current.Path != "" {
				worktrees = append(worktrees, current)
				current = WorktreeInfo{}
			}
			continue
		}

		// Parse key-value pairs
		if strings.HasPrefix(line, "worktree ") {
			current.Path = strings.TrimPrefix(line, "worktree ")
		} else if strings.HasPrefix(line, "branch ") {
			branchRef := strings.TrimPrefix(line, "branch ")
			// Extract branch name from refs/heads/...
			current.Branch = strings.TrimPrefix(branchRef, "refs/heads/")
		} else if strings.HasPrefix(line, "bare") {
			// This is the main entry for a bare repo
			current.IsMain = true
		}
	}

	// Don't forget the last entry
	if current.Path != "" {
		worktrees = append(worktrees, current)
	}

	return worktrees
}

// parseStatusOutput parses `git status --porcelain=v2 --branch`
func (e *CommandExecutor) parseStatusOutput(output string, status *Status) {
	if output == "" {
		return
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Header lines start with #
		if strings.HasPrefix(line, "#") {
			// Parse branch info from header
			// Format: "# branch.oid <commit>" or "# branch.head <branch-name>"
			if strings.HasPrefix(line, "# branch.head ") {
				status.Branch = strings.TrimPrefix(line, "# branch.head ")
			}
			continue
		}

		// Status lines have format: X Y ...
		// X = staged status, Y = unstaged status
		if len(line) < 2 {
			continue
		}

		// Porcelain v2 format: "1 <XY> ..." or "2 <XY> ..." or "u <XY> ..." or "? ..."
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "1", "2": // Ordinary changed entries
			if len(parts) < 2 {
				continue
			}
			xy := parts[1]
			if len(xy) >= 2 {
				x := xy[0] // Staged status
				y := xy[1] // Unstaged status

				// Count modifications
				if x != '.' {
					status.Staged++
				}
				if y != '.' && y != ' ' {
					status.Modified++
				}
			}

		case "u": // Unmerged (conflicts)
			status.Conflicts++

		case "?": // Untracked
			status.Untracked++
		}
	}
}

// parseAheadBehind parses output of `git rev-list --left-right --count @{u}...HEAD`
// Format: "5\t0" means 5 ahead, 0 behind
func (e *CommandExecutor) parseAheadBehind(output string, status *Status) {
	if output == "" {
		return
	}

	parts := strings.Split(strings.TrimSpace(output), "\t")
	if len(parts) != 2 {
		return
	}

	// First number is behind count, second is ahead count
	behind, err1 := strconv.Atoi(parts[0])
	ahead, err2 := strconv.Atoi(parts[1])

	if err1 == nil && err2 == nil {
		status.Behind = behind
		status.Unpushed = ahead
	}
}

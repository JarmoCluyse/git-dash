package project

import (
	"fmt"
	"strings"

	"github.com/jarmocluyse/git-dash/internal/git"
)

// getIconForStatusType returns the icon for a given status type
func getIconForStatusType(statusType StatusType) string {
	switch statusType {
	case StatusClean:
		return ""
	case StatusDirty:
		return ""
	case StatusAhead:
		return ""
	case StatusConflict:
		return ""
	case StatusError:
		return ""
	default:
		return ""
	}
}

// formatStatusCounts formats status counts into a compact string
// Examples: "3", "3 5", "3 2 5"
func formatStatusCounts(status *git.Status) string {
	if status == nil {
		return ""
	}

	parts := []string{}

	// Conflicts (highest priority)
	if status.Conflicts > 0 {
		parts = append(parts, fmt.Sprintf("%d", status.Conflicts))
	}

	// Modified/staged (uncommitted changes)
	totalChanges := status.Modified + status.Staged
	if totalChanges > 0 {
		parts = append(parts, fmt.Sprintf("%d", totalChanges))
	}

	// Untracked files
	if status.Untracked > 0 {
		parts = append(parts, fmt.Sprintf("%d", status.Untracked))
	}

	// Unpushed commits
	if status.Unpushed > 0 {
		parts = append(parts, fmt.Sprintf("%d", status.Unpushed))
	}

	// Behind commits
	if status.Behind > 0 {
		parts = append(parts, fmt.Sprintf("%d", status.Behind))
	}

	return strings.Join(parts, " ")
}

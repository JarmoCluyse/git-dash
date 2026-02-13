package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/jarmocluyse/git-dash/internal/project"
)

// listItem wraps a repository or worktree for display in bubbles.list
type listItem struct {
	repo           *project.Repository
	worktree       *project.Worktree
	isRepo         bool
	index          int // For worktree tree rendering (0=first, -1=last)
	total          int // Total worktrees for parent repo
	maxNameWidth   int // Max name width for alignment
	maxBranchWidth int // Max branch width for alignment
}

// Implement list.Item interface
func (i listItem) FilterValue() string {
	if i.isRepo {
		return i.repo.DisplayName()
	}
	// Use worktree name + branch for filtering
	return i.worktree.GetWorktreeName() + " " + i.worktree.GetBranchName()
}

// Title returns the main title line
func (i listItem) Title() string {
	if i.isRepo {
		return formatRepoTitle(i.repo)
	}
	return formatWorktreeTitle(i.worktree, i.index, i.total, i.maxNameWidth, i.maxBranchWidth)
}

// Description returns the secondary line (used for status info)
func (i listItem) Description() string {
	if i.isRepo {
		return formatRepoDescription(i.repo)
	}
	return formatWorktreeDescription(i.worktree)
}

// buildListItems converts repositories into list items with nested worktrees
func buildListItems(repos []*project.Repository) []list.Item {
	items := make([]list.Item, 0)

	for _, repo := range repos {
		// Calculate max widths for alignment within this repo's worktrees
		maxNameWidth := 0
		maxBranchWidth := 0

		if repo.IsBare && len(repo.Worktrees) > 0 {
			for _, wt := range repo.Worktrees {
				nameLen := len(wt.GetWorktreeName())
				if nameLen > maxNameWidth {
					maxNameWidth = nameLen
				}
				branchLen := len(wt.GetBranchName()) + 2 // +2 for icon and space
				if branchLen > maxBranchWidth {
					maxBranchWidth = branchLen
				}
			}
		}

		// Add the repo itself
		items = append(items, listItem{
			repo:   repo,
			isRepo: true,
		})

		// Add nested worktrees if it's a bare repo
		if repo.IsBare && len(repo.Worktrees) > 0 {
			total := len(repo.Worktrees)
			for idx, wt := range repo.Worktrees {
				items = append(items, listItem{
					worktree: wt,
					isRepo:   false,
					index:    idx,
					total:    total,
					// Store padding info for alignment
					maxNameWidth:   maxNameWidth,
					maxBranchWidth: maxBranchWidth,
				})
			}
		}
	}

	return items
}

// formatRepoTitle returns the formatted title for a repository
// Format: icon repo-name  icon branch-name  status-text icon
func formatRepoTitle(repo *project.Repository) string {
	icon := repo.GetRepoIcon()
	name := repo.DisplayName()

	// Build base title
	base := fmt.Sprintf("%s %s", icon, name)

	// Add branch and status for non-bare repos
	if !repo.IsBare && repo.Error == nil {
		// Add branch info if available
		if repo.Status != nil && repo.Status.Branch != "" {
			branchIcon := getBranchIcon(repo.Status.Branch)
			base = fmt.Sprintf("%s  %s %s", base, branchIcon, repo.Status.Branch)
		}

		// Add status
		statusText := repo.GetStatusText()
		statusIcon := repo.GetStatusIcon()

		if statusText != "" {
			return fmt.Sprintf("%s  %s %s", base, statusText, statusIcon)
		}
		// Show just the icon if clean
		return fmt.Sprintf("%s  %s", base, statusIcon)
	}

	return base
}

// formatRepoDescription returns error info (or empty if no error)
func formatRepoDescription(repo *project.Repository) string {
	if repo.Error != nil {
		return repo.GetErrorMessage()
	}
	return ""
}

// formatWorktreeTitle returns the formatted title for a worktree
// Format: ├─ name  icon branch-name  status-text icon
func formatWorktreeTitle(wt *project.Worktree, index, total, maxNameWidth, maxBranchWidth int) string {
	var prefix string
	if index == total-1 {
		prefix = "└─"
	} else {
		prefix = "├─"
	}

	name := wt.GetWorktreeName()
	branch := wt.GetBranchName()
	branchIcon := getBranchIcon(branch)

	// Pad name to align branch icons
	paddedName := fmt.Sprintf("%-*s", maxNameWidth, name)

	// Build branch part with icon
	branchPart := ""
	if branch != "" {
		branchPart = fmt.Sprintf("%s %s", branchIcon, branch)
	}

	// Pad branch to align status
	paddedBranch := fmt.Sprintf("%-*s", maxBranchWidth, branchPart)

	// Always add status (even if clean)
	statusText := wt.GetStatusText()
	icon := wt.GetStatusIcon()

	if statusText != "" {
		return fmt.Sprintf("%s %s  %s  %s %s", prefix, paddedName, paddedBranch, statusText, icon)
	}
	// Show just the icon if clean
	return fmt.Sprintf("%s %s  %s  %s", prefix, paddedName, paddedBranch, icon)
}

// getBranchIcon returns an icon based on branch name conventions
func getBranchIcon(branch string) string {
	lowerBranch := strings.ToLower(branch)

	// Main/Master branches
	if lowerBranch == "main" || lowerBranch == "master" {
		return ""
	}

	// Development branches
	if lowerBranch == "develop" || lowerBranch == "dev" || lowerBranch == "development" {
		return ""
	}

	// Feature branches
	if strings.HasPrefix(lowerBranch, "feature/") || strings.HasPrefix(lowerBranch, "feat/") {
		return ""
	}

	// Hotfix branches
	if strings.HasPrefix(lowerBranch, "hotfix/") {
		return ""
	}

	// Bugfix branches
	if strings.HasPrefix(lowerBranch, "bugfix/") || strings.HasPrefix(lowerBranch, "fix/") || strings.HasPrefix(lowerBranch, "bug/") {
		return ""
	}

	// Release branches
	if strings.HasPrefix(lowerBranch, "release/") {
		return ""
	}

	// Default branch icon
	return ""
}

// formatWorktreeDescription returns empty string (we put everything in title)
func formatWorktreeDescription(wt *project.Worktree) string {
	return ""
}

// newListDelegate creates a custom delegate for rendering list items
func newListDelegate() list.DefaultDelegate {
	d := list.NewDefaultDelegate()

	// Customize the delegate rendering
	d.ShowDescription = false // Don't show description line
	d.SetSpacing(0)

	// Apply custom styles
	d.Styles.SelectedTitle = selectedItemStyle
	d.Styles.SelectedDesc = selectedItemStyle
	d.Styles.NormalTitle = normalItemStyle
	d.Styles.NormalDesc = normalItemStyle

	return d
}

// createList creates a new bubbles list with repositories
func createList(repos []*project.Repository, width, height int) list.Model {
	items := buildListItems(repos)
	delegate := newListDelegate()

	l := list.New(items, delegate, width, height)
	l.Title = "Git Dashboard"
	l.SetShowStatusBar(false) // Hide status bar (item count isn't meaningful with nested structure)
	l.SetShowHelp(false)      // We'll render custom help
	l.Styles.Title = titleStyle

	return l
}

// updateListSize updates the list dimensions
func updateListSize(l *list.Model, width, height int) {
	l.SetSize(width, height)
}

// getSelectedRepo returns the repository for the currently selected item
// Returns nil if a worktree is selected (for future use)
func getSelectedRepo(l list.Model) *project.Repository {
	item := l.SelectedItem()
	if item == nil {
		return nil
	}

	li, ok := item.(listItem)
	if !ok {
		return nil
	}

	if li.isRepo {
		return li.repo
	}

	// Selected item is a worktree, not a repo
	return nil
}

// applyStatusStyles applies color styles based on status type
// This is called during rendering to colorize status indicators
func applyStatusStyle(text string, statusType project.StatusType) string {
	var style = normalItemStyle

	switch statusType {
	case project.StatusClean:
		style = statusCleanStyle
	case project.StatusDirty:
		style = statusDirtyStyle
	case project.StatusAhead:
		style = statusAheadStyle
	case project.StatusConflict:
		style = statusConflictStyle
	case project.StatusError:
		style = statusErrorStyle
	}

	return style.Render(text)
}

// formatListView wraps the list view with additional styling
func formatListView(listView string) string {
	return strings.TrimRight(listView, "\n")
}

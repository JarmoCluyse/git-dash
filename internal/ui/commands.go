package ui

import (
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jarmocluyse/git-dash/internal/config"
	"github.com/jarmocluyse/git-dash/internal/git"
	"github.com/jarmocluyse/git-dash/internal/project"
)

// loadRepositoriesCmd loads all repositories from config
// Spawns a goroutine per repository path for maximum concurrency
func loadRepositoriesCmd(executor git.GitExecutor, cfg *config.Config) tea.Cmd {
	return func() tea.Msg {
		repos := loadAllRepositories(executor, cfg.RepositoryPaths)
		return repoLoadedMsg{
			repos: repos,
			err:   nil,
		}
	}
}

// loadAllRepositories loads all repositories in parallel
func loadAllRepositories(executor git.GitExecutor, paths []string) []*project.Repository {
	var wg sync.WaitGroup
	repos := make([]*project.Repository, len(paths))

	// Spawn goroutine for each repository path
	for i, path := range paths {
		wg.Add(1)
		go func(index int, repoPath string) {
			defer wg.Done()
			repos[index] = loadSingleRepository(executor, repoPath)
		}(i, path)
	}

	wg.Wait()
	return repos
}

// loadSingleRepository loads a single repository with all its data
// Performs git operations in parallel where possible
func loadSingleRepository(executor git.GitExecutor, path string) *project.Repository {
	repo := &project.Repository{
		Path: path,
	}

	// Check if it's a repository
	isRepo, err := executor.IsRepository(path)
	if err != nil {
		repo.Error = err
		return repo
	}
	if !isRepo {
		repo.Error = err // err from IsRepository check
		return repo
	}

	// Check if it's bare
	isBare, err := executor.IsBareRepository(path)
	if err != nil {
		repo.Error = err
		return repo
	}
	repo.IsBare = isBare

	if isBare {
		// Load worktrees for bare repos
		repo.Worktrees = loadWorktrees(executor, repo)
	} else {
		// Load status for normal repos
		repo.Status = loadStatus(executor, path)
	}

	return repo
}

// loadWorktrees loads all worktrees for a bare repository
// Loads each worktree in parallel
func loadWorktrees(executor git.GitExecutor, repo *project.Repository) []*project.Worktree {
	wtInfos, err := executor.ListWorktrees(repo.Path)
	if err != nil {
		// If we can't list worktrees, return empty slice
		return []*project.Worktree{}
	}

	// Filter out the bare repo itself (IsMain=true with no branch)
	actualWorktrees := []git.WorktreeInfo{}
	for _, info := range wtInfos {
		// Skip the bare repo entry (it has IsMain=true but no Branch)
		if info.IsMain && info.Branch == "" {
			continue
		}
		actualWorktrees = append(actualWorktrees, info)
	}

	var wg sync.WaitGroup
	worktrees := make([]*project.Worktree, len(actualWorktrees))

	// Load status for each worktree in parallel
	for i, info := range actualWorktrees {
		wg.Add(1)
		go func(index int, wtInfo git.WorktreeInfo) {
			defer wg.Done()
			worktrees[index] = &project.Worktree{
				Path:       wtInfo.Path,
				Branch:     wtInfo.Branch,
				ParentRepo: repo,
				Status:     loadStatus(executor, wtInfo.Path),
			}
		}(i, info)
	}

	wg.Wait()
	return worktrees
}

// loadStatus loads git status for a path
func loadStatus(executor git.GitExecutor, path string) *git.Status {
	status, err := executor.GetStatus(path)
	if err != nil {
		// Return nil status on error (will show as clean)
		return nil
	}
	return status
}

// refreshAllCmd refreshes status for all repositories
// Updates status in parallel for maximum performance
func refreshAllCmd(executor git.GitExecutor, repos []*project.Repository) tea.Cmd {
	return func() tea.Msg {
		refreshAllStatuses(executor, repos)
		return refreshCompleteMsg{}
	}
}

// refreshAllStatuses refreshes status for all repos and worktrees in parallel
func refreshAllStatuses(executor git.GitExecutor, repos []*project.Repository) {
	var wg sync.WaitGroup

	for _, repo := range repos {
		if repo.Error != nil {
			continue // Skip repos with errors
		}

		if repo.IsBare {
			// Refresh each worktree
			for _, wt := range repo.Worktrees {
				wg.Add(1)
				go func(worktree *project.Worktree) {
					defer wg.Done()
					worktree.Status = loadStatus(executor, worktree.Path)
				}(wt)
			}
		} else {
			// Refresh normal repo
			wg.Add(1)
			go func(r *project.Repository) {
				defer wg.Done()
				r.Status = loadStatus(executor, r.Path)
			}(repo)
		}
	}

	wg.Wait()
}

// startRefreshTimer starts a timer that triggers periodic refreshes
func startRefreshTimer() tea.Cmd {
	return tea.Tick(30*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

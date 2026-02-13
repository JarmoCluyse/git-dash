# git-dash

A fast, elegant Terminal User Interface (TUI) for monitoring multiple git repositories, with first-class support for bare repositories and git worktrees.

## Features

- **Multi-Repository Monitoring**: Track multiple git repositories from a single dashboard
- **Bare Repository Support**: Full support for bare repositories and their worktrees
- **Fast Parallel Loading**: Concurrent git operations for instant repository status
- **Professional UI**: Clean Nerd Font icons and properly aligned columns
- **Rich Status Information**: See branch names, modification counts, and sync status at a glance
- **Keyboard Navigation**: Fully keyboard-driven interface with vim-style bindings

## Requirements

- **Go 1.25.2 or later**
- **Nerd Font**: A patched font with icon support (e.g., JetBrains Mono Nerd Font, Fira Code Nerd Font)
  - Install from: https://www.nerdfonts.com/
  - Without a Nerd Font, icons will display as squares or question marks

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/JarmoCluyse/git-dash.git
cd git-dash

# Build the binary
go build -o git-dash ./cmd/git-dash

# Install to your PATH (optional)
sudo mv git-dash /usr/local/bin/
```

### Using Go Install

```bash
go install github.com/JarmoCluyse/git-dash/cmd/git-dash@latest
```

## Configuration

Create a configuration file at `~/.config/git-dash/config.yaml`:

```yaml
repositories:
  - path: /home/user/projects/my-project.git
    name: My Project
  - path: /home/user/projects/another-repo
    name: Another Repo
```

### Environment Variable Expansion

You can use environment variables in your configuration:

```yaml
repositories:
  - path: ${HOME}/projects/my-project.git
    name: My Project
  - path: ${WORKSPACE}/repo
    name: Workspace Repo
```

## Usage

### Basic Usage

```bash
# Use default config location (~/.config/git-dash/config.yaml)
git-dash

# Use custom config file
git-dash -config /path/to/config.yaml

# Development mode (uses config.development.yaml)
make dev
```

### Keyboard Controls

- `↑/k`: Move up
- `↓/j`: Move down
- `r`: Refresh all repositories
- `?`: Show help
- `q`: Quit

## Understanding the Display

### Repository Icons

- `` : Bare repository
- `` : Normal repository
- `` : Error loading repository

### Branch Icons

- `` : main/master branch
- `` : develop branch
- `` : feature branch
- `` : hotfix branch
- `` : bugfix branch
- `` : release branch
- `` : other branches

### Status Icons

- `` : Clean working directory
- `` : Modified files
- `` : Ahead of remote
- `` : Behind remote
- `` : Merge conflicts
- `` : Untracked files
- `` : Error

### Example Output

```
 git-dash.git
├─ current   v2      3 5 
└─ v1        main    

 my-project   main     2 
```

This shows:
- A bare repo `git-dash.git` with two worktrees
  - `current` worktree on `v2` branch: 3 modified files, 5 untracked files, ahead of remote
  - `v1` worktree on `main` branch: clean
- A normal repo `my-project` on `main` branch: 2 modified files, ahead of remote

## Architecture

git-dash v2 is built with clean architecture principles:

```
cmd/git-dash/          # Application entry point
internal/
  config/              # Configuration loading
  git/                 # Git operations abstraction
  project/             # Domain models (Repository, Worktree, Status)
  ui/                  # Bubbletea TUI implementation
```

### Key Design Decisions

1. **Separation of Concerns**: Clear boundaries between UI, business logic, and git operations
2. **Testability**: Comprehensive unit tests with mock-based testing (gomock)
3. **Performance**: Parallel git operations using goroutines
4. **View-Only**: No destructive git operations for safety
5. **Interface-Based**: Dependency injection for easy testing and flexibility

## Development

### Project Structure

```bash
# Run tests
make test

# Run with coverage
make coverage

# Lint code
make lint

# Generate mocks
go generate ./...

# Build
make build

# Run in development mode
make dev
```

### Testing

All modules have comprehensive test coverage:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific module tests
go test ./internal/config/...
go test ./internal/git/...
go test ./internal/project/...
```

## Migration from v1

git-dash v2 is a complete rewrite and is not compatible with v1:

### Breaking Changes

- **Configuration Format**: Now uses YAML instead of custom format
- **No CLI Arguments**: Configuration is file-based only
- **No Actions**: Removed action/keybinding system (view-only for now)
- **No Theme System**: Simplified to single built-in theme
- **New UI**: Complete TUI rewrite using Bubbletea

### Migration Steps

1. Convert your old config to the new YAML format
2. Remove any action configurations (not supported in v2)
3. Update any scripts that relied on v1 CLI arguments
4. Install a Nerd Font if you haven't already

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT License - See [LICENSE](LICENSE) for details.

## Acknowledgments

- Built with [Bubbletea](https://github.com/charmbracelet/bubbletea) for the TUI
- Styled with [Lipgloss](https://github.com/charmbracelet/lipgloss)
- Icons from [Nerd Fonts](https://www.nerdfonts.com/)

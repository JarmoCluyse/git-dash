# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.0.0] - 2026-02-13

### Complete Rewrite

Version 2.0.0 is a complete rewrite of git-dash from the ground up with clean architecture principles, better performance, and improved user experience.

### Added

- **Clean Architecture**: Clear separation between config, git operations, domain models, and UI
- **Bare Repository Support**: First-class support for bare repositories and git worktrees
- **Parallel Loading**: All repository status checks run concurrently using goroutines
- **Professional Icons**: Migrated from emojis to Nerd Font icons throughout the UI
  - Branch-specific icons (main, develop, feature, hotfix, bugfix, release)
  - Repository type icons (bare vs normal repositories)
  - Status icons (clean, dirty, ahead, behind, conflicts, untracked, error)
- **Column Alignment**: Proper padding and alignment for worktree displays
- **Branch Display**: Normal (non-bare) repositories now show current branch name
- **Comprehensive Testing**: Full test coverage with gomock-based unit tests
  - 12 tests in config module
  - 5 test suites in git module
  - 3 test suites in project module
- **YAML Configuration**: Structured configuration with environment variable support
- **Keyboard Navigation**: Vim-style keybindings (j/k, arrows, ?, q, r)
- **Help View**: Built-in help screen showing all keyboard shortcuts
- **Error Handling**: Graceful error displays with specific error icons
- **Loading States**: Visual feedback during repository scanning

### Changed

- **Configuration Format**: Migrated from custom format to YAML
- **UI Framework**: Rewritten using Bubbletea and Lipgloss
- **Git Operations**: New abstraction layer with clean interface
- **Status Parsing**: Improved git status parsing with better error handling
- **Display Format**: Tree-style display for worktrees with proper icons
- **Performance**: Significantly faster startup due to parallel operations

### Removed

- **CLI Arguments**: Configuration is now file-based only (no command-line repo specification)
- **Action System**: Removed custom action and keybinding configuration
- **Theme Management**: Removed theme system in favor of built-in styling
- **Multiple Pages**: Simplified to single list view (removed settings, details, action-config pages)
- **Directory Explorer**: Removed separate directory exploration component
- **Custom Logging**: Removed custom logging system
- **Service Layer**: Removed service abstraction layer for theme management

### Breaking Changes

- Configuration files from v1 are not compatible and must be migrated to YAML format
- No backward compatibility with v1 command-line interface
- Custom actions and keybindings are not supported
- Theme customization is not available (uses built-in theme only)
- View-only operations (no git command execution from UI)

### Migration Guide from v1

1. **Configuration**: Convert your old config to YAML format:
   ```yaml
   repositories:
     - path: /path/to/repo.git
       name: My Repo
   ```

2. **Scripts**: Update any scripts that invoked git-dash with CLI arguments to use the config file instead

3. **Nerd Fonts**: Install a Nerd Font for proper icon display (see README.md)

4. **Actions**: Custom actions are not supported in v2 - this is a view-only tool

### Technical Details

- **Go Version**: Requires Go 1.25.2 or later
- **Dependencies**: 
  - charmbracelet/bubbletea v1.2.4
  - charmbracelet/lipgloss v1.0.0
  - charmbracelet/bubbles v0.20.0
  - go.uber.org/mock v0.5.0 (dev)
  - gopkg.in/yaml.v3 v3.0.1

### Documentation

- Comprehensive README with installation, usage, and architecture documentation
- Icon reference guide (NERD_FONT_ICONS.md)
- Contributing guidelines (CONTRIBUTING.md)
- Security policy (SECURITY.md)
- Code of conduct (CODE_OF_CONDUCT.md)
- GitHub issue templates and pull request template

---

## [1.x] - Previous Versions

All v1.x releases are deprecated and not compatible with v2.0.0. Please refer to git history for v1 changelog information.

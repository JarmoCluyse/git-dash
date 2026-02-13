# Branch Display for Normal Repositories - FIXED

## Problem
- Normal (non-bare) repositories were not showing their current branch name
- Only bare repos with worktrees were showing branch information
- Both bare and normal repos appeared to use the same folder icon

## Solution

### 1. Added Branch Field to Status Struct
**File**: `internal/git/interface.go`

Added `Branch string` field to the `Status` struct to capture the current branch name.

### 2. Parse Branch from Git Status Output
**File**: `internal/git/parser.go`

Updated `parseStatusOutput()` to extract branch name from `git status --porcelain=v2 --branch` header:
```
# branch.head main
```

The parser now captures this and stores it in `status.Branch`.

### 3. Display Branch for Normal Repos
**File**: `internal/ui/list.go`

Updated `formatRepoTitle()` to show branch information for non-bare repositories:
- Shows branch icon based on branch name (using `getBranchIcon()`)
- Displays branch name next to repo name
- Format: `icon repo-name  icon branch-name  status`

## Display Examples

### Before
```
 my-repo     3 5 
 bare-repo.git
├─ current   v2    3 
└─ main      main  
```

### After
```
 my-repo   main     3 5 
 bare-repo.git
├─ current   v2      3 
└─ main      main    
```

## Icon Clarification

Both icons are correct but different:
- **Bare repo** (\uE5FF): `` - Folder icon
- **Normal repo** (\uF07C): `` - Open folder icon

The difference is subtle in some fonts, but they are distinct icons in Nerd Fonts.

## Testing

✅ All tests passing
✅ Build successful
✅ Branch parsing verified with test

## Files Modified

1. `internal/git/interface.go` - Added `Branch` field to `Status`
2. `internal/git/parser.go` - Parse branch from status header
3. `internal/ui/list.go` - Display branch for normal repos

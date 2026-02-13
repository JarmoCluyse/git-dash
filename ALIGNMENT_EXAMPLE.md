# Display Alignment

The worktrees are now properly aligned in columns:

## Before (Not Aligned)
```
 git-dash.git
├─ current  v2 3 5 
└─ v1  main  
```

## After (Aligned)
```
 git-dash.git
├─ current    v2      3 5 
└─ v1         main    
```

## Alignment Strategy

1. **Name Column**: All worktree names are left-padded to the same width
2. **Branch Column**: All branch icons + names are left-padded to the same width  
3. **Status Column**: Status indicators naturally align since branches are padded

## Implementation

- `maxNameWidth`: Calculated from longest worktree name in the repo
- `maxBranchWidth`: Calculated from longest branch name + icon (2 chars)
- Format: `├─ {name:<maxNameWidth}  {branch:<maxBranchWidth}  {status}`

## Example with Varying Lengths

```
 my-project.git
├─ main         main              
├─ feature      feature/login    3 
├─ dev          develop          5 2 
└─ hotfix-123   hotfix/bug-fix   1 2 
```

All columns align vertically regardless of name/branch length!

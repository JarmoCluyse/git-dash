# Repository Icon Update

## Change
Updated the icon for normal (non-bare) repositories to be more distinct from bare repositories.

## Icons

| Repository Type | Icon | Unicode | Description |
|----------------|------|---------|-------------|
| **Bare Repo**   |  | \uE5FF | Folder - indicates storage/archive |
| **Normal Repo** |  | \uF1D3 | Git logo - clearly a working git repository |

## Visual Difference

### Before
Both icons were folder-based and looked too similar:
- Bare:   (folder)
- Normal:  (open folder)

### After  
Now clearly distinct:
- Bare:   (folder - storage)
- Normal:  (git logo - working repo)

## Display Examples

**Normal Repository:**
```
 my-project   main     3 
```

**Bare Repository with Worktrees:**
```
 git-dash.git
├─ current   v2      3 
└─ v1        main    
```

## Rationale

- **Bare repos ()** - Use folder icon since they're essentially storage/archive directories
- **Normal repos ()** - Use git logo to clearly indicate it's an active git working tree
- **Visual clarity** - Icons are now immediately distinguishable at a glance

## Files Modified

- `internal/project/repository.go` - Changed normal repo icon from \uF07C to \uF1D3

## Build & Test Status

✅ Build successful
✅ All tests passing

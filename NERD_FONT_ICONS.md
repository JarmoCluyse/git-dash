# Nerd Font Icons Reference

All icons have been successfully converted to Nerd Font icons!

## Branch Icons (internal/ui/list.go)

| Branch Type | Icon | Unicode | Description |
|-------------|------|---------|-------------|
| main/master | \uF418 |  | Crown - primary branch |
| develop/dev | \uE702 |  | Cog - development branch |
| feature/*   | \uF0AD |  | Wrench - feature work |
| hotfix/*    | \uF0F3 |  | Fire extinguisher - critical fixes |
| bugfix/*    | \uF188 |  | Bug - bug fixes |
| release/*   | \uF135 |  | Rocket - releases |
| default     | \uE0A0 |  | Git branch - other branches |

## Repository Icons (internal/project/repository.go)

| Type | Icon | Unicode | Description |
|------|------|---------|-------------|
| Bare repo   | \uE5FF |  | Folder - bare repository (storage) |
| Normal repo | \uF1D3 |  | Git logo - working repository |
| Error       | \uF467 |  | Circle X - error state |

## Status Icons (internal/project/formatters.go)

| Status | Icon | Unicode | Description |
|--------|------|---------|-------------|
| Clean    | \uF058 |  | Check circle - clean state |
| Dirty    | \uF071 |  | Warning - uncommitted changes |
| Ahead    | \uF062 |  | Arrow up - unpushed commits |
| Conflict | \uF06A |  | Exclamation circle - merge conflicts |
| Error    | \uF057 |  | X circle - error state |
| Unknown  | \uF128 |  | Question - unknown state |

## Status Count Icons (internal/project/formatters.go)

| Type | Icon | Unicode | Description |
|------|------|---------|-------------|
| Modified  | \uF044 |  | Pencil - modified files |
| Conflicts | \uF06A |  | Exclamation - conflicts |
| Untracked | \uF128 |  | Question - untracked files |
| Unpushed  | \uF062 |  | Arrow up - unpushed commits |
| Behind    | \uF063 |  | Arrow down - behind remote |

## Example Display

```
Git Dashboard

  git-dash.git
 ├─ current   v2      3 5 
 └─ v1        main    

 my-project   main     3 

q: quit • r: refresh • ↑/↓: navigate
```

## Requirements

You must have a **Nerd Font** installed for icons to display properly.

Popular options:
- [FiraCode Nerd Font](https://github.com/ryanoasis/nerd-fonts/releases)
- [JetBrainsMono Nerd Font](https://github.com/ryanoasis/nerd-fonts/releases)
- [Hack Nerd Font](https://github.com/ryanoasis/nerd-fonts/releases)

## Testing

All tests pass with the new icons:
```bash
go test ./internal/project/...
# PASS
# ok      github.com/jarmocluyse/git-dash/internal/project    0.002s
```

## Files Modified

1. `internal/ui/list.go` - Branch icons
2. `internal/project/repository.go` - Repo and error icons
3. `internal/project/formatters.go` - Status and count icons
4. `internal/project/project_test.go` - Updated test expectations

# Git-Track

A cobra CLI that monitors git repos for uncommitted changes.

## Commands

- `git-track add <path>` — track a repo (validates it exists and is a git repo)
- `git-track list` — list tracked repos
- `git-track remove <path>` — stop tracking (matches normalized path)
- `git-track status` — check all tracked repos for dirty state

## Build

```powershell
go build -o build/git-track.exe .
```

## Project structure

- `main.go` — entrypoint, calls `cmd.Execute()`
- `cmd/` — cobra command definitions (add, list, remove, status, root)
- `internal/git/` — thin wrapper around `git` CLI commands (30s timeout)
- `internal/monitor/` — aggregates git status per repo; `Check` for local, `CheckWithRemote` also fetches
- `internal/store/` — JSON persistence at `%APPDATA%/git-track/repos.json` (Windows) or `~/.config/git-track/repos.json` (Unix)

## Key details

- Single module (`git-track`), Go 1.26.2, only dep is `spf13/cobra`
- No tests, no CI, no linter config, no formatter config
- Paths are normalized for duplicate detection (`filepath.Clean` + `strings.ToLower`)
- Git operations use `exec.CommandContext` with a 30s timeout
- `status` command uses `Check` (local only); `CheckWithRemote` exists but is not wired to any command

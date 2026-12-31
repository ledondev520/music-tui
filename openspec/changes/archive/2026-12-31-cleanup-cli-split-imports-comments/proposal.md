# Cleanup CLI split imports and comments

## Why
Splitting `main.go` into per-domain files (round 462) mis-grouped imports (standard library mixed with internal packages) and left duplicated doc comments above several declarations.

## What Changes
- Regroup `import` blocks in `cmd/music-tui/cli_*.go` and `main.go`: standard library first, blank line, then internal packages.
- Remove duplicated consecutive doc comment lines introduced by the split.

No behavior change; pure formatting cleanup.

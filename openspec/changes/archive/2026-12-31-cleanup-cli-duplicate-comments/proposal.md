# Remove duplicated doc comment blocks from CLI files

## Why
The round-462 main.go split left 82 duplicated doc comment blocks above declarations in `cmd/music-tui/cli_*.go` and `main.go` (same comment repeated once, separated by a blank line). Round 463 only removed the single-line duplicates; multi-line blocks remain.

## What Changes
- Delete the second copy of every adjacent duplicated comment block in `cmd/music-tui/cli_*.go` and `main.go`, keeping one copy directly above its declaration.
- No code or behavior change.

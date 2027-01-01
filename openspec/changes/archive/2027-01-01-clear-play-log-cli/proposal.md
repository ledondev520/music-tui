## Why

The append-only play log feeds listening statistics (`--listening-stats`, TUI overlay `8`) and is never trimmed. Unlike play history (`--clear-history`) and cumulative stats (`--clear-stats`), there is no way to reset it from the CLI, so a user who wants a fresh listening-statistics period cannot clear only the log without wiping history or stats.

## What Changes

- `store.PlayLogCount() (int, error)` and `store.ClearPlayLog() (int, error)` (new `play_log.go` additions in `history.go`): count and delete every append-only play-log row, leaving `play_history`, `track_stats`, tracks, playlists and settings untouched.
- New CLI mode `--clear-play-log` (History & stats help group): prints `Cleared N play-log entries`; with `--dry-run` prints `Would clear N play-log entries` without deleting. Mutually exclusive with other modes, counted in `modeCount`; no `--dry-run`-combined-mode changes needed beyond the existing allow condition.
- README command table row and `TestHelpIsGroupedAndComplete` flag list updated; specs and tests added.

## Capabilities

- `cli-launcher`: `--clear-play-log` mode.
- `playback-history`: play-log reset behaviour.

## Impact

- `internal/store/history.go`, `cmd/music-tui/cli_args.go`, `cmd/music-tui/cli_history.go`, `cmd/music-tui/main.go`, tests, README, CHANGELOG.

## Non-Goals

- No TUI shortcut; the overlay stays read-only with respect to the log.
- No change to history or cumulative statistics.

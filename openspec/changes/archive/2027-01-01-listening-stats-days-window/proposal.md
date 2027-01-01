# Proposal: listening-stats-days-window

## Why

Listening statistics always aggregate the whole play log. Mature listening
trackers (Last.fm, Spotify, Apple Music replay) offer time windows such as
"last 7 days" or "last 30 days" so listeners can see recent habits rather
than an all-time total. A days window is the smallest useful version and
composes with the existing `--query` filter and M3U export.

## What Changes

- New modifier `--listening-stats-days <N>` (positive integer, requires
  `--listening-stats` or `--listening-stats-json`): restricts the play log to
  rows whose UTC timestamp falls on or after the start of the UTC day
  `N-1` days before today (today counts as day 1; rows with a zero timestamp
  are excluded). It applies to `--listening-stats`, `--listening-stats-json`
  and `--listening-stats-export`, and composes with `--query` and `--dry-run`.
- `store.FilterPlayLogDays(rows, now, days)` implements the window (days <= 0
  returns rows unchanged).
- Help text, README command table and `--help` completeness test updated.

## Impact

- `internal/store/listening_stats.go`, `cmd/music-tui/cli_stats.go`,
  `cmd/music-tui/cli_args.go`, `cmd/music-tui/main.go`, `README.md`, tests
  and specs.

# Proposal: history-days-and-scrobble-window

## Why

`--listening-stats-days <N>` lets users look at recent listening statistics,
but the neighbouring history views — `--history`, `--history-json`,
`--scrobble-export` and `--scrobble-export-json` (plus `--export-out` M3U
exports of history) still always cover the full history. Recent-play review
and scrobbler sync feeds (Last.fm "recent tracks" exports, ListenBrainz
submissions) are usually about a recent window. One shared `--days <N>`
modifier keeps the CLI consistent and avoids duplicating the window logic.

## What Changes

- New modifier `--days <N>` (positive integer) accepted with `--history`,
  `--history-json`, `--scrobble-export`, `--scrobble-export-json` (alone or
  with `--export-out`/`--query`/`--limit`): keeps only history entries whose
  play time is within the last N UTC days (today is day 1; entries with a
  zero timestamp are excluded). Rejected with exit code 2 otherwise.
- Reuses `store.FilterRecentDays(entries, now, days)` (same semantics as
  `store.FilterPlayLogDays`), applied in `runHistory`, `runHistoryJSON`,
  `runScrobbleExport` and `runScrobbleExportJSON` through a shared
  `loadHistoryEntries(st, days)` helper.
- Help text, README command row, `--help` completeness test, tests.

## Impact

- `internal/store/history.go`, `cmd/music-tui/cli_history.go`,
  `cmd/music-tui/cli_args.go`, `cmd/music-tui/main.go`, `README.md`, tests
  and specs.

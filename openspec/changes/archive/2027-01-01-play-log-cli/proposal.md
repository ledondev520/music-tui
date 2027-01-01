# Proposal: play-log-cli

## Why

Listening statistics (`--listening-stats`) aggregate the append-only play log
but nothing lets advanced users inspect the raw journal. Scrobblers
(Last.fm, ListenBrainz) and maturity-grade music tools expose the raw
listening history with exact timestamps, including repeated plays of the
same track, so users can audit or migrate it. `--history` is deduplicated
and capped at 100 rows; `--play-log` exposes every recorded play.

## What Changes

- New read-only modes `--play-log` (text) and `--play-log-json` (JSON):
  list every play-log row (newest first) whose track still exists in the
  library. Text: `<played_at RFC3339 or -><TAB><artist><TAB><title><TAB><album>`
  lines and a final `<N> plays`; JSON: array of objects with `track_id`,
  `artist`, `title`, `album`, `path`, `duration_ms`, `format`, `played_at`
  (`null` when zero); empty log prints `0 plays` / `[]`.
- Composes with `--days <N>` (window via `store.FilterPlayLogDays`), `--query`
  (track search semantics) and `--limit <N>` (first N rows).
- Help text (Library group, after `--listening-stats-export`), README rows,
  tests and specs.

## Impact

- `internal/store/listening_stats.go` (or history.go) helper
  `JoinPlayLog(rows, tracks)`, `cmd/music-tui/cli_stats.go` runners,
  `cmd/music-tui/cli_args.go`, `cmd/music-tui/main.go`, `README.md`, tests.

## Why

`--stats` / `--stats-json` only report library size and format counts. The play history table already records every play timestamp, so the CLI can answer the questions listeners actually ask: how many tracks were played per day or week, which tracks were played the most, and the total listening time. Mature music players (foobar2000, MusicBee, Plexamp) surface this as a "listening statistics" view.

## What Changes

- New `--listening-stats` mode prints a listening summary from `play_history`: total plays, total listening time (sum of track durations), busiest day, a per-day breakdown `YYYY-MM-DD<TAB>plays<TAB>total duration` sorted newest first, and the top 5 tracks by play count.
- New `--listening-stats-json` prints the same data as a JSON object `{total_plays, total_duration_ms, busiest_day, days: [{date, plays, duration_ms}], top_tracks: [{id, artist, title, plays}]}`.
- Both accept `--limit <N>` to bound the number of day rows (0 = all), and `--query <q>` to restrict plays to tracks matching the search query.
- Store: new migration adds an append-only `play_log(id, track_id, played_at)` table written on every successful play (`RecordPlayAt`), because `play_history` keeps only the newest row per track and `track_stats` has no per-day breakdown. `Store.PlayLogRows() ([]PlayHistoryEntry, error)` returns every row newest first.

## Capabilities

- `cli-launcher`: new requirements for `--listening-stats` / `--listening-stats-json` with scenarios.

## Impact

- `cmd/music-tui/cli_args.go`, `cmd/music-tui/cli_stats.go` (new runners), `cmd/music-tui/main.go` dispatch, `cmd/music-tui/main_test.go` help flags slice, `internal/store/history.go`, tests, README, CHANGELOG.

## Non-Goals

- No TUI overlay in this change.
- Clearing the recent history only clears `play_history`, not `play_log`; a dedicated clear command is out of scope.

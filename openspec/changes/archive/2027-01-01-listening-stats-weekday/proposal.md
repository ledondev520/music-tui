# Proposal: listening-stats-weekday

## Why

Daily, artist and album views are in place, but listeners cannot see which
weekday they listen most. Mature listening trackers (Last.fm listening
reports, Apple Music replay, Plex) break listening down by weekday to show
habit patterns. The streak counters cover runs of days; a weekday breakdown
shows the weekly rhythm.

## What Changes

- `store.AggregateListeningStats` gains `Weekdays []ListeningStatsWeekday`
  (`weekdays`): a fixed 7-entry array Monday..Sunday with `weekday`
  (`Mon`..`Sun`), `plays` and `duration_ms`. Plays with a zero timestamp are
  excluded from weekday buckets; the query filter applies.
- `--listening-stats` prints `Weekday: <Mon..Sun><TAB><plays><TAB><duration>`
  lines (only weekdays with plays, Monday first) after the daily rows;
  `--listening-stats-json` adds the `weekdays` array.
- The `8` overlay renders a `By weekday` section (heading + one row per
  weekday with plays, Monday first) between the daily rows and `Top tracks`,
  re-aggregated by the `/` filter.

## Impact

- `internal/store/listening_stats.go`, `cmd/music-tui/cli_stats.go`,
  `internal/tui/render_listening_stats.go`, `internal/tui/listening_stats.go`,
  `internal/tui/i18n.go`, `README.md`, tests and specs.

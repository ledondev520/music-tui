## Context

`play_history(id, track_id, played_at)` stores one row per play (played_at is unix nanoseconds). `track_stats` keeps cumulative counts per track. The CLI `--stats` counts tracks and formats only.

## Decisions

- Add `Store.PlayHistoryRows() ([]PlayHistoryRow, error)` where `PlayHistoryRow{TrackID string; PlayedAt time.Time}`; rows returned ordered by `played_at DESC, id DESC` (newest first). `On` dates are computed in UTC (`time.Unix(0, playedAt).UTC().Format("2006-01-02")`) so output is deterministic across time zones.
- Note: `RecordPlayAt` keeps only the newest row per track in `play_history` (PlayHistoryLimit = 200 distinct tracks), so the per-track history is a deduplicated "latest play per track" list. `track_stats` holds the cumulative play count per track, not per day. Aggregating by day from `play_history` therefore undercounts repeats of the same track on the same day; to make daily statistics truthful this change adds `play_log(id, track_id, played_at)` written by `RecordPlayAt` (append-only, not trimmed) and aggregates from it. The TUI and CLI surfaces stay read-only over `play_log`.
- Aggregate in `cli_stats.go`: join with `AllTracks()` by ID to get duration and display fields; keep only IDs present in the library (history rows for pruned tracks are deleted already). `--query` filters track rows with `library.TrackMatchesTokens` before aggregation.
- `total_duration_ms` sums each play's track duration; `plays` counts rows per UTC day; `days` sorted by date descending; `top_tracks` sorted by plays descending then title ascending, capped at 5.
- `busiest_day` picks the day with most plays (ties broken by the most recent date); empty history prints zeros and `busiest_day: null`.
- `--limit` truncates the `days` slice only (consistent with `--limit` in `--list-tracks` etc.); `top_tracks` stays at 5.

## 文档职责

README command-line table and CHANGELOG updated; no ARCHITECTURE change (no new table or state ownership).

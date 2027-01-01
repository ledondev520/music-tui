# Design: top-played-days-window

- `store.FilterPlayStatDays(entries []PlayStatEntry, now time.Time, days int) []PlayStatEntry`:
  days <= 0 returns entries unchanged; otherwise keeps entries with non-zero
  `LastPlayedAt` and `LastPlayedAt.UTC()` not before the UTC midnight of
  `today-(days-1)` (identical boundary to FilterRecentDays).
- `runTopPlayed` / `runTopPlayedJSON` gain a `days int` parameter and read
  via `loadTopPlayedEntries(st, days)` = `TopPlayedTracks(0)` +
  `store.FilterPlayStatDays(entries, historyClock(), days)`.
- `cli_args.go`: `--days` validation accepts `topPlayedSet` /
  `topPlayedJSONSet` in the allowed-mode set; message updated to list them.

# Design: history-days-and-scrobble-window

- `store.FilterRecentDays(entries []RecentEntry, now time.Time, days int) []RecentEntry`:
  days <= 0 returns entries unchanged; otherwise returns entries with
  non-zero `PlayedAt` and `PlayedAt.UTC()` not before the UTC midnight of
  `today-(days-1)` (same boundary rule as `FilterPlayLogDays`).
- `cliArgs.historyDays int` (0 = all). Flag `--days` registered in the
  History & stats help group right after `--limit`; validation: positive
  integer; requires one of `historySet`, `historyJSONSet`, `scrobbleExportSet`,
  `scrobbleExportJSONSet` else exit 2 with `--days requires --history,
  --history-json, --scrobble-export or --scrobble-export-json`.
- `runHistory`, `runHistoryJSON`, `runScrobbleExport`, `runScrobbleExportJSON`
  gain a `days int` parameter (0 keeps current behaviour) and read entries
  via `loadHistoryEntries(st, days)` which calls `st.RecentTrackEntries(0)`
  then `store.FilterRecentDays(entries, historyClock(), days)`
  (`var historyClock = time.Now` overridable in tests).
- Query filter, sorting, limit and `--export-out` M3U output run after the
  window, so they compose naturally.

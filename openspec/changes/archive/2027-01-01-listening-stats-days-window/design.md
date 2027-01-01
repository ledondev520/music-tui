# Design: listening-stats-days-window

- `FilterPlayLogDays(rows, now, days)`: when `days <= 0` returns `rows`;
  otherwise `today := now.UTC().Truncate(24h)` (date at UTC midnight via
  `time.Date(y,m,d,0,0,0,0,time.UTC)`) and `since := today.AddDate(0,0,-(days-1))`;
  keeps rows with `!PlayedAt.IsZero() && !PlayedAt.UTC().Before(since)`.
- CLI validation: `--listening-stats-days` must parse as a positive integer
  (else exit 2 with message), and requires `--listening-stats` or
  `--listening-stats-json` (else exit 2). `--dry-run` allowed with
  `--listening-stats-export` unchanged.
- CLI plumbing: `cliArgs.listeningStatsDays int` (0 = all time).
  `runListeningStats`, `runListeningStatsJSON`, `runListeningStatsExport`
  take a `days int` parameter and call a shared `loadListeningStatsRows(st, days)`
  that reads `PlayLogRows` and applies `store.FilterPlayLogDays(rows, time.Now(), days)`.
  Export path calls `store.ListeningStatsTracks(rows, tracks, query)` with
  the filtered rows. `computeListeningStats(st, query, limit, days)` aggregates
  the filtered rows directly with `store.AggregateListeningStats` so the
  same window applies to the summary and rankings.
- Deterministic tests call the store filter with fixed `now`; CLI tests use
  relative timestamps (now.AddDate(0,0,-k)) so they do not depend on the clock.

# Design: listening-stats-streaks

- Streaks are computed from the distinct UTC dates present in `res.Days`
  (excluding the synthetic `"unknown"` bucket). Days are `YYYY-MM-DD`, so
  lexicographic order equals chronological order; `res.Days` is already
  sorted newest first.
- Longest: walk the sorted dates, extending the run while consecutive dates
  differ by exactly one day (`time.AddDate(0,0,1)`).
- Current: count how many of the newest dates form a consecutive run that
  ends at the most recent day, only when that most recent day is today's UTC
  date (`time.Now().UTC()`); otherwise 0. A test hook `now func() time.Time`
  (package var `listeningStatsNow`) keeps this deterministic.
- Format: `streakLabel(n)` returns `1 day` for 1 and `N days` otherwise;
  text lines are `Current streak: <label>` / `Longest streak: <label>`
  emitted right after `Busiest day`. JSON fields are integers.
- TUI: two new pair rows after `Busiest day`; `listeningStatsHeaderRows`
  counts 5 summary rows (up from 3). Empty log renders no header rows.
- i18n keys `listening_current_streak`, `listening_longest_streak`,
  `listening_streak_days`, `listening_streak_day`.

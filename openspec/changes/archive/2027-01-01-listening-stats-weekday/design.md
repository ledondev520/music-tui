# Design: listening-stats-weekday

- Weekday derived from `PlayedAt.UTC().Weekday()`; index `(int(wd)+6)%7` maps
  Monday to 0 so the array is Monday-first. Zero `PlayedAt` rows are skipped
  for weekdays (they still count toward totals and the `unknown` day bucket).
- `ListeningStatsWeekday{Weekday string \`json:"weekday"\`, Plays int,
  DurationMs int64}`; labels `Mon Tue Wed Thu Fri Sat Sun`.
- CLI text: only entries with `Plays > 0`, fixed Monday-first order.
- TUI: helpers `listeningStatsWeekdayEntries()` (entries with plays) and
  `listeningStatsWeekdayRows()` = 1 + played count, or 0 when none played.
  `renderListeningStatsPair(label, plays, duration)` rows reuse the daily
  row styling (label = localized short weekday name via i18n keys
  `weekday_mon`..`weekday_sun` mapped from the store label).
- `listeningStatsHeaderRows` grows by `listeningStatsWeekdayRows()`.

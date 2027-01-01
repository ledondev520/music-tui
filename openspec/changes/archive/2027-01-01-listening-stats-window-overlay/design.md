# Design: listening-stats-window-overlay

- Window presets `var listeningStatsWindowPresets = []int{0, 7, 30, 90}`
  (days; 0 = all time). `cycleListeningStatsWindow()` advances `lsDays` to
  the next preset, then calls `recomputeListeningStats()` which computes
  rows via `store.FilterPlayLogDays(a.lsRows, time.Now(), a.lsDays)` and
  aggregates with `store.AggregateListeningStats(rows, a.lsTracks, a.lsQuery, 0)`.
  Cursor and scroll reset; the status bar is untouched.
- Exports (`w`, `W`) derive tracks from the same windowed rows through a
  helper `a.listeningStatsRows()` so filters, windows and exports agree.
- Title chip: `listening_window_chip` template `Last %d days` (ZH `近 %d 天`)
  rendered after the filter chip via `ansiStyled("  "+..., subtext0, "", true)`.
- Keybinding: `b(actionListeningStatsCycleWindow, []string{"d"}, "d", "d",
  "hint_window", "action_listening_stats_cycle_window", groupObject, 37,
  allScopes(scopeOverlayListeningStats))`. Search scope (`scopeInputSearch`)
  does not include the action, so typing `d` in the filter input is unaffected.
- `lsDays` is reset in `closeOverlay` alongside `lsQuery` and in
  `openListeningStatsOverlay`.
- i18n: `action_listening_stats_cycle_window`, `listening_window_chip`,
  `hint_window`. README generated key table comes from `go generate`.

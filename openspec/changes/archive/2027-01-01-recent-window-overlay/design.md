# Design: recent-window-overlay

- State: `recentDays int` on the recent overlay struct (0 = all time).
  `recentWindowPresets = []int{0, 7, 30, 90}` shared with listening stats by
  value (new slice `recentWindowPresets` in recent.go).
- `recentWindowVisible() bool { return a.recentDays > 0 }`.
- `a.recentWindowEntries()` pairs `recentTracks[i]` with `recentTimes[i]`
  (missing time = zero) into `[]store.RecentEntry`, then applies
  `store.FilterRecentDays(entries, recentClock(), a.recentDays)`; a package
  var `recentClock = time.Now` allows deterministic tests.
- `recentViewLen()` / `recentIndexOf()` consult the windowed indices first:
  keep a `rWindow []int` slice of original positions passing the window plus
  the current filter, or recompute on demand (`recentWindowedIndices()`)
  returning indices into `recentTracks`.  Filtering order: window first, then
  query; `rFiltered` stores positions into `recentTracks` as today, so
  `recentIndexOf` intersects: when `rFiltered != nil`, walk `rFiltered`
  skipping entries outside the window; otherwise walk the window indices.
  To keep the hot path O(1), cache `recentWindowIdx []int` recomputed by
  `recomputeRecentWindow()` whenever `recentDays`, `recentTracks`,
  `recentTimes` or `rQuery` change.
- `cycleRecentWindow()`: advance `recentDays`, `recomputeRecentWindow()`,
  `recentCursor = 0`, `ovlScrollRow = 0`, `keepRecentCursorVisible()`.
- Removal/clear/undo actions keep operating on `recentTracks` positions
  obtained through `recentIndexOf`, so a windowed view removes the right
  underlying entry.  Clearing resets `recentWindowIdx`.
- Title chip: `listening_window_chip` ("Last %d days") reused.
- Keybinding: `b(actionReplayCycleWindow, []string{"d"}, "d", "d",
  "hint_window", "action_replay_cycle_window", groupObject, 37,
  allScopes(scopeOverlayRecent))`. i18n `action_replay_cycle_window` EN
  "Cycle history window" / ZH "切换历史时间窗口".

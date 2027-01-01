# Design: top-played-window-overlay

- State: `tpDays int` (0 = all time) and `tpWindow []int` (positions in
  `tpEntries` passing the window; nil when tpDays == 0).
- `topPlayedWindowPresets = []int{0, 7, 30, 90}`, `topPlayedClock = time.Now`
  (test hook).
- `topPlayedBaseIndices()` returns `tpWindow` when non-nil else all indexes.
  `topPlayedViewLen()` and `topPlayedIndexOf()` consult `tpFiltered` first
  then `tpWindow` then full list, like the recent overlay.
- `recomputeTopPlayedWindow()`: for tpDays <= 0 clears tpWindow; otherwise
  keeps entries with non-zero `LastPlayedAt` not before the UTC midnight of
  today-(days-1) (same boundary rule as store.FilterRecentDays), then calls
  `refreshTopPlayedFilter()`.
- `cycleTopPlayedWindow()`: advance tpDays, reset cursor/scroll, recompute,
  keep cursor visible.
- `applyTopPlayedFilter`, `refreshTopPlayedFilter`, `clearTopPlayedFilter`
  iterate base indices instead of all entries; when clearing the filter the
  cursor maps to the real entry as before.
- Every place that replaces tpEntries (load in update.go, sort in
  recent_top_sort.go, remove/clear/undo in top_played.go) calls
  `recomputeTopPlayedWindow()` instead of `refreshTopPlayedFilter()` /
  `recomputeTopPlayedFilter()` so the window index cache stays in sync.
- Export uses `topPlayedDisplayedTracks()` (displayed order, filtered and
  windowed).
- Keybinding rank 37, label `hint_window`, desc `action_top_played_cycle_window`
  (EN "Cycle most-played window" / ZH "切换最常播放时间窗口"); title chip
  reuses `listening_window_chip`.

# Design: mixed-window-presets

- `windowPresets = []int{0, 1, 7, 30, 90, 365}` shared package var; each
  overlay reuses it (the per-overlay preset vars are removed). Tests that
  asserted the old 4-state cycle (4 presses back to all) must now press 6
  times; update them to iterate `len(windowPresets)` and assert the sequence.
- Singular chip: `listening_window_chip_one` = `Last 1 day` (ZH `近 1 天`) and
  plural `listening_window_chip` = `Last %d days` (ZH `近 %d 天`), used by a
  small helper `windowChipLabel(days int) string` in render_listening_stats.go
  and reused by recent/top-played title rendering.
- The 365-day window crosses year boundaries; `FilterPlayLogDays` /
  `FilterRecentDays` subtract days on the UTC date so leap years are fine.

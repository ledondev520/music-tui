# Proposal: mixed-window-presets

## Why

The recent (`5`), most-played (`6`) and listening-statistics (`8`) overlays
all cycle the same fixed preset list (all, 7, 30, 90 days) with `d`. There
is no way to look at a single day (today) or a year; listeners reviewing
"what did I play today" or "this year" are the most common mature-app
shortcuts (Spotify's "Today", Last.fm's "last 365 days").

## What Changes

- Extend the shared cycle presets to `all → 1 → 7 → 30 → 90 → 365 days → all`
  (6 states) in all three overlays (`replay.cycle_window`,
  `top_played.cycle_window`, `listening_stats.cycle_window`). The title chip
  reads `Last 1 day` (singular) or `Last N days`.
- `store.FilterPlayLogDays` / `store.FilterRecentDays` already treat days=1
  as "today only"; no store change needed other than a test for 365.

## Impact

- `internal/tui/listening_stats.go`, `internal/tui/recent.go`,
  `internal/tui/top_played.go`, `internal/tui/i18n.go`, `internal/tui/render_listening_stats.go`,
  `internal/tui/render_overlays.go`, README, tests and specs.

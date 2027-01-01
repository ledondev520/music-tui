# Proposal: recent-window-overlay

## Why

The `5` recently-played overlay always lists the full history. The CLI now
has `--history --days <N>` and the listening-statistics overlay has `d` to
cycle a day window; the recent overlay — the view listeners actually open
to review what they just played — should get the same window. Recent items
carry their play time in `recentTimes`, so filtering can happen in memory.

## What Changes

- New action `replay.cycle_window` bound to `d` in the recently-played
  overlay scope (not in the search input). Each press cycles all / last 7 /
  30 / 90 days, filtering `recentTracks`/`recentTimes` through
  `store.FilterRecentDays` (today is day 1; zero timestamps excluded while
  windowed), refreshing the active `/` filter, resetting cursor and scroll.
- `rDays int` in the recent overlay state, reset on close and open. The
  overlay title shows a `Last N days` chip when windowed. `w` M3U export
  and the overlaid actions (play, queue, like, info, add to playlist, jump)
  all operate on the windowed view, since they resolve through
  `recentViewLen()`/`recentTrackAt()`.
- Help/README key table regenerated; feature row updated; specs and tests.

## Impact

- `internal/tui/keymap.go`, `internal/tui/recent.go`,
  `internal/tui/render_overlays.go`, `internal/tui/state.go`,
  `internal/tui/keys.go`, `internal/tui/i18n.go`, `README.md`, tests and
  specs.

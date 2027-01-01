# Proposal: top-played-window-overlay

## Why

The `6` most-played overlay lists all-time cumulative play counts. The
recently-played overlay and listening statistics now both offer a `d`
window cycle; giving the most-played overlay the same key lets listeners
see "what have I been playing most lately", which is how Last.fm and
Apple Music "replays" present recent habits.

## What Changes

- New action `top_played.cycle_window` bound to `d` in the most-played
  overlay scope (not in the search input). Each press cycles all / last 7 /
  30 / 90 days, keeping entries whose last play time falls inside the
  window (today is day 1; entries with a zero last-played time are excluded
  while windowed), refreshing the `/` filter, resetting cursor and scroll.
- `tpDays int` + `tpWindow []int` in the top-played overlay state, reset on
  close and open. Title shows a `Last N days` chip when windowed. `w`
  export, remove, like, info, add-to-playlist and jump actions all operate
  on the windowed view.
- Help/README key table regenerated, README feature row, specs and tests.

## Impact

- `internal/tui/keymap.go`, `internal/tui/top_played.go`,
  `internal/tui/recent_top_sort.go`, `internal/tui/update.go`,
  `internal/tui/render_overlays.go`, `internal/tui/state.go`,
  `internal/tui/keys.go`, `internal/tui/i18n.go`, `README.md`, tests and
  specs.

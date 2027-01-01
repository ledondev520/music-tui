# Proposal: listening-stats-window-overlay

## Why

The CLI gained `--listening-stats-days <N>` so statistics can be restricted
to a recent window, but the `8` overlay still always aggregates the whole
play log. Listeners who check recent habits inside the TUI should get the
same window without leaving the app.

## What Changes

- New action `listening_stats.cycle_window` (`ActionID`) bound to `d` in the
  listening-stats overlay scope (not in search input, where `d` types text).
  Each press cycles the window through `all → 7 days → 30 days → 90 days →
  all`, applies `store.FilterPlayLogDays` to the loaded play-log snapshot,
  re-aggregates (with the active `/` filter) and resets cursor and scroll.
- `lsDays int` in `ListeningStatsState` (0 = all time), reset on close and
  open. The overlay title shows a localized window chip (`Last 7 days` etc.)
  when a window is active; the footer/help lists the key.
- `w` and `W` exports use the windowed rows (they already operate on
  `lsRows`), so exports match the displayed statistics.

## Impact

- `internal/tui/keymap.go`, `internal/tui/listening_stats.go`,
  `internal/tui/render_listening_stats.go`, `internal/tui/state.go`,
  `internal/tui/i18n.go`, `README.md`, goldens, tests and specs.

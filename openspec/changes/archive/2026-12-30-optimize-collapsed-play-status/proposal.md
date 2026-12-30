# Proposal: optimize-collapsed-play-status

## Why

When the right panel is collapsed, the track-list header renders the compact
play status via `buildCollapsedPlayStatus`, which still uses the pre-declared
lipgloss style `styleTrackRowPlayingAccent` for the title (allocating style
render output per frame), concatenates segments with `+`, and calls
`formatDuration` twice plus a separate string join for `mm:ss/mm:ss`.

## What Changes

- Replace `styleTrackRowPlayingAccent.Render(...)` calls with `ansiStyled`
  (blue, bold) — the same bytes in TrueColor, with the existing fallback.
- Use `formatTimePair`-style stack formatting for the compact `pos/dur` time
  string (no spaces around the slash), avoiding `formatDuration` string
  allocations and `+` concatenation.
- Remove the now-unused `styleTrackRowPlayingAccent` declaration if no other
  callers remain.

## Impact

- Capability: TUI collapsed right-panel status.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.

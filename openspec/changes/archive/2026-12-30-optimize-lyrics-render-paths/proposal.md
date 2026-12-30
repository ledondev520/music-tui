# Proposal: optimize-lyrics-render-paths

## Why

The lyrics panel is the hottest remaining lipgloss path in the fullscreen view:
every visible lyric row goes through `lyricStyleForDistance(...).Width(w).Render`,
which allocates style copies, splits lines, pads and re-wraps even though rows
are already truncated single-line strings. The active/cursor decorations and the
plain-lyrics path use `lipgloss` `Style.Render` similarly. `BenchmarkViewFullscreen10K`
allocates ~784 times per frame, largely from these lyric style renders.

## What Changes

- Render each centred lyric row with `centerLines` (already byte-identical to
  lipgloss `Align(Center).Width(w)` plus foreground/bold, with lipgloss
  fallback for non-TrueColor profiles and overlong rows) instead of
  `lyricDistanceStyles[...].Width(w).Render`.
- Replace `styleLyricActiveText`, `styleLyricBrowseText`,
  `styleLyricBrowseBorder`, `styleLyricBrowseIcon` and `styleLyricPlain`
  renders with `ansiStyled`/`centerLines` equivalents.
- Drop `lyricDistanceStyles` and the now-unused lyric lipgloss styles.

## Impact

- Capability: TUI fullscreen lyrics rendering.
- Pure implementation optimisation (`skip_specs: true`), golden snapshots must
  stay byte-identical.

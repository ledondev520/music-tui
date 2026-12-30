# Proposal: optimize-group-and-playlist-render

## Why

`BenchmarkRenderGroupList10K` (~218 allocs/op) and
`BenchmarkRenderAddToPlaylistOverlay` (~43-65 allocs/op) are noisier than the
normal view: the group list and playlist list rows still go through
`fitWidth` / `ansiStyled` intermediate strings per visible row, and the
playlist picker builds row strings before `renderScrollableOverlayLazy`
clips them again.

## What Changes

- Render group-list and playlist-list rows directly into the panel builder
  via `writeRowPlain`-style helpers where the row is a plain icon + name +
  count layout, keeping the selected gradient path unchanged.
- Avoid the double row construction in the add-to-playlist overlay by
  writing plain rows with `writeStyled` into one builder.

## Impact

- Capability: TUI group list, playlist list, add-to-playlist overlay.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.

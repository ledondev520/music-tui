# Proposal: optimize-playlist-list-direct-writes

## Why

The playlist-list row loop renders every non-selected row by building a
plain string (`fitWidth`, `writeOpenFgHex`, `writeFitWidthLeftRow`) and
then re-scanning it with `ansiStyled(...)` for the Ascii/quantised path.
`BenchmarkRenderPlaylistListLevel` still allocates ~699 objects per
frame, most of them the per-row `fitWidth` padding strings and the
selected-row `Render` padding.  The panel border also falls back to
lipgloss whenever a selected row's ANSI-styled text is present (Ascii
profile `ansiStyled` emits plain text so it fits, but the per-row work
still allocates intermediate strings).

## What Changes

- On the TrueColor/Ascii fast path, write each playlist row directly
  into the row builder: profile resolved once (`useFg` already exists;
  add `usePlain := profile == "Ascii"` and use direct `writeSpaces` for
  padding instead of `fitWidth` string concatenation).
- Write the selected row's marquee `Render` padding straight into the
  row builder via `WriteCentered`/`Render` only when needed (avoid the
  intermediate `fitWidth` when the name fits).
- Skip `fitWidth` for the playlist name when it fits: write name +
  `writeSpaces` padding directly.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
- Fewer allocations per frame in the playlist list panel.

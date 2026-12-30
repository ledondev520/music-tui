# Proposal: fix-ascii-playlist-row-styling

## Why

In the `Ascii` colour profile (no-colour terminals, `NO_COLOR`) the
playlist list level still emits raw 24-bit SGR prefixes for the favourites
heart and the track-count column (`writeOpenFgBoldHex` / `writeOpenFgHex`),
and wraps every row with the colourless `ansiStyled` output. The rows
therefore contain unclosed, unquantised escape sequences while every other
surface emits plain text in this profile. The leftover SGR makes
`measurePanelLinesInto` reject the panel content, so `renderPanelBorder`
falls back to lipgloss `Style.Render` (the whole panel is re-wrapped and
re-measured), and the rows show true-colour sequences even in a terminal
asked for no colour.

## What Changes

- In `Ascii`, playlist list rows are emitted as plain text (no SGR for the
  heart, count column or row wrapper), matching the colourless output of
  every other direct-row writer.
- Update the cross-profile legacy equivalence test to compare against the
  colourless profile-aware output, and refresh the `playlist-list` golden
  fixture for the Ascii profile.
- Behaviour in `TrueColor`, `ANSI256` and `ANSI` profiles is unchanged
  (byte-identical).

## Impact

- `internal/tui/render_tab_playlist.go`: `renderPlaylistListLevel` row
  assembly.
- `internal/tui/playlist_list_rows_test.go`: Ascii expectation.
- `internal/tui/testdata/golden/playlist-list.golden`: Ascii golden.
- Pure implementation / colourless-output fix; no user-facing feature
  change apart from removing stray escapes in no-colour mode.

# Proposal: optimize-playlist-list-rows

## Why

`renderPlaylistListLevel` formats every playlist row with `fmt.Sprintf`,
`fitWidthLeft`, `fgColor`/`fgColorBold` concatenations and `ansiStyled`,
allocating several intermediate strings per row even though the row width and
count template are fixed for the frame and the non-selected rows are plain.

## What Changes

- Pre-split the localized `playlist_track_count` template once per frame
  (`writeFitWidthLeftRow`-style) and write plain rows directly into the panel
  builder, styled with `writeStyled`-equivalent open/close sequences.
- Pre-grow the builder like the other panels.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

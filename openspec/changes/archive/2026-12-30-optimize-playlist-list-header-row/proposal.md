# Proposal: optimize-playlist-list-header-row

## Why

`renderPlaylistListLevel` builds its section title with `ansiStyled(...)`
and then clips `title + gap + collapsedPlayStatus` through `clipToWidth`
every frame, allocating the styled title string and the combined header.
The TrueColor/Ascii case where the collapsed status is absent or fits can
be written straight into the panel builder.

## What Changes

- Write the playlist list header row directly into the pre-sized panel
  builder for TrueColor and Ascii, retaining `clipToWidth` for overflow
  and quantised profiles.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

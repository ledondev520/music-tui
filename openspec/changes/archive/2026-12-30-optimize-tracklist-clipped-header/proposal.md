# Proposal: optimize-tracklist-clipped-header

## Why

When the Local/Playlist track-list header overflows or the collapsed play
status makes the line too tight, `renderSharedTrackList` fallback branches
build the whole header by string concatenation
`title + ansiStyled(trackListCountText(...), overlay0, "", false) +
filterChip + rightAnnotation + strings.Repeat(" ", gap) + playStatus`
before `clipToWidth`; quantised profiles also format the header this way.
Those paths construct multiple styled intermediate strings and a repeated
spaces string every frame while the header is clipped.

## What Changes

- Build the clipped header line in one builder (title, styled count, filter
  chip, right annotation, gap spaces, status) and clip once, avoiding the
  `strings.Repeat` and the `ansiStyled` count string in the fallback
  branches where possible.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

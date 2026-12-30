# Proposal: optimize-playlist-max-col-width

## Why

`refreshPlListMaxColW` computes the widest localized "N tracks" text via
`fmt.Sprintf(T("playlist_track_count"), pl.TrackCount)` for every playlist
when the list changes, and `renderPlaylistListLevel` also falls back to
`fmt.Sprintf(T("playlist_track_count"), pl.TrackCount)` inside the row loop
when the count template is not simple.  `countTextWidth`/`splitCountTemplate`
already exist to measure the template without formatting.

## What Changes

- Use `countTextWidth(T("playlist_track_count"), pl.TrackCount)` in
  `refreshPlListMaxColW` so the width is computed from the template parts
  and digit count without building a formatted string; keep the `fmt`
  fallback inside `countTextWidth` for non-simple templates.

## Impact

- No user-visible change.
- Pure implementation optimisation (`skip_specs: true`).

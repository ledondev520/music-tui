# Proposal: add-tracks-bulk-toggle

## Why

The inline playlist "add tracks" panel toggles one track at a time with
`Enter`; adding or removing every track matching the current filter requires
repeating the key for every row.  Mature playlist editors offer a
"select/deselect all shown" action.

## What Changes

- Bind `Ctrl+A` in the add-tracks input scope to
  `playlist.add_tracks_toggle_all`: apply the same add/remove semantics as
  `Enter` to every currently listed result (respecting the active query and
  format preference):
  - When any listed track is not yet in the playlist (after applying the
    pending `addDelta` session changes), every listed track is added.
  - Otherwise every listed track is removed.
  - Each track updates `addDelta` and triggers the same
    `cmdAddTrackToPlaylist` / `cmdRemoveTrackFromPlaylist` persistence as a
    single toggle, so the status summary on `Esc` reports accurate
    add/remove counts and the playlist state stays consistent.
- An empty result list is a no-op.
- Help/keyboard tables regenerate via `go generate ./...`; EN/ZH labels and
  descriptions added.

# Proposal: optimize-tracklist-row-profile-hoist

## Why

`renderSharedTrackList` writes every plain row through `writeRowPlain`,
which resolves `lipgloss.ColorProfile().Name()` inside the call.  The
track list renders many rows per frame, so the profile is looked up once
per row instead of once per frame.

## What Changes

- Resolve the profile name once before the row loop in
  `renderSharedTrackList` and call `writeRowPlainProfile` for the plain
  selected/unselected rows.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

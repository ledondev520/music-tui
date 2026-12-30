# Proposal: optimize-dialog-overlay-rows

## Why

The compact dialog overlays (delete-playlist confirm, add-to-playlist
picker/create, queue title/empty rows) construct their title and body
rows with `ansiStyled` concatenations each frame.  On the TrueColor and
Ascii profiles these styled rows can be written into pre-sized builders
with the same SGR segment boundaries.

## What Changes

- Add a small helper to write an overlay title row directly for TrueColor
  and Ascii, and use it for the queue, delete-playlist confirm and
  add-to-playlist overlays.
- Write the delete-playlist and add-to-playlist body rows through small
  builders for the same profiles, falling back to the legacy `ansiStyled`
  path for quantised profiles.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

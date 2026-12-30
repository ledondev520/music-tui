# Proposal: optimize-control-part-styling

## Why

`controlBarParts` builds the playback-control segments and styles the
mode icon and favourite heart with `ansiStyled` per frame, re-resolving the
color profile for each call.  The control bar is rendered on the mini
player, mini lyrics and fullscreen player every frame, so unstyled icon
text with a pre-computed style prefix (or a plain string in Ascii) can be
used instead.

## What Changes

- Build the mode icon and heart segments with an already-styled prefix
  string computed once per `controlBarParts` call (using profile checks),
  or reuse a small helper that wraps `writeStyledText` semantics for a
  single icon string.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

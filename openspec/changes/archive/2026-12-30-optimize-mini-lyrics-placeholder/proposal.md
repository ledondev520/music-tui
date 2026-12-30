# Proposal: optimize-mini-lyrics-placeholder

## Why

The mini lyrics panel (both the legacy path and the direct-row builder)
renders its loading spinner and "no lyrics" placeholder through
`ansiStyled(...)` followed by `centerBlock(...)`.  For TrueColor/Ascii
these styled single-line placeholders can be written with `writeStyledText`
and centred directly into the content builder, avoiding the intermediate
styled strings and the `centerBlock` rescan.

## What Changes

- In `buildMiniLyricsContentDirect` and `buildMiniLyricsContentLegacy`,
  build the spinner/placeholder row directly for TrueColor/Ascii via a
  small builder and `writeStyledText`, then centre vertically/horizontally
  with `centerBoxDirect`/`centerBlock` as before.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

# Proposal: optimize-lyric-deco-writers

## Why

Both decorated lyric row writers (`writeActiveLyricLine` and
`writeBrowseCursorLine`) still build the centred lyric text via
`ansiStyled(text, ...)` and the browse cursor's left marker via
`ansiStyled(" "+ic, overlay1, "", false)` before appending to the builder.
For TrueColor and Ascii these styled segments can be written with
`writeStyledOpen`/reset (or plain text in Ascii) straight into the
caller's builder, removing two allocations per decorated row.

## What Changes

- Replace the `ansiStyled` calls in `writeActiveLyricLine` and
  `writeBrowseCursorLine` for the TrueColor/Ascii case with direct
  `writeStyledOpen`/reset segments (plain in Ascii); keep the `ansiStyled`
  fallback for quantised profiles so colour quantisation stays identical.
- Handle the same for the `writeStyledCenteredLine` fallback already used
  elsewhere (no change needed).

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

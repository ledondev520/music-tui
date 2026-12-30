# Proposal: optimize-full-player-direct-rows

## Why

`buildFullPlayerContent` builds the cover, title, artist, album, progress
bar, time pair and controls as separate row builders, joins them with
`joinVerticalCenter`, then calls `centerBlock` to pad the block to the
panel dimensions.  The rows can be written directly into a single
pre-sized builder that is already padded to the panel width `w`, so the
separate join and second pass disappear.

## What Changes

- Add a direct-row fast path in `buildFullPlayerContent` for TrueColor
  and Ascii profiles when the width is at least 6 columns and the artist
  and album marquees fit: write every row padded to `w` straight into one
  builder.
- Keep `buildFullPlayerContentLegacy` as the fallback for quantised
  profiles, narrow widths, overflow and marquee fallbacks.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

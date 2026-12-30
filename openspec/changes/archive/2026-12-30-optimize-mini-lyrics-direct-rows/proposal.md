# Proposal: optimize-mini-lyrics-direct-rows

## Why

`buildMiniLyricsContent` builds the lyrics panel, title, meta, progress
bar, time pair and controls as separate row strings and joins them with
`joinVerticalCenter`.  With the direct-row writers already available, the
rows below the lyrics area can be appended straight into one pre-sized
builder, eliminating the per-row builders and the vertical join copy.

## What Changes

- Add a direct-row fast path in `buildMiniLyricsContent` for TrueColor
  and Ascii profiles when the width is at least 4 columns and the meta
  marquee fits: write the top blank row, the lyrics area rows padded to
  `w`, and the title/meta/dividers/bar/time/controls rows directly into
  one builder.
- Keep `buildMiniLyricsContentLegacy` as the fallback for quantised
  profiles, narrow widths, overflow and marquee fallbacks.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

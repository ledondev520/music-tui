# Proposal: optimize-mini-player-direct-rows

## Why

`buildMiniPlayerContent` builds each row of the mini player (cover, title,
meta, lyric, progress bar, time pair, controls) in its own `strings.Builder`
or helper string, then hands the thirteen blocks to `joinVerticalCenter` to
pad and join them.  The helper writers already exist and can write straight
into one pre-sized content builder, removing the per-row builders and the
vertical join copy.

## What Changes

- Add a direct-row path in `buildMiniPlayerContent` used for TrueColor and
  Ascii profiles when the width is at least 4 columns and the meta marquee
  fits: write the cover block, blank rows, title gradient, meta marquee,
  dividers, lyric, progress bar, time pair and controls directly into one
  pre-sized builder, padded to exactly `w` columns as `joinVerticalCenter`
  would.
- Extract `writeControls(sb *strings.Builder, w int) bool` (used by
  `buildControls`) so the controls row can be appended directly; fallback
  paths keep `writeCenterLines`.
- Keep the existing implementation as `buildMiniPlayerContentLegacy` as the
  fallback for quantised profiles, narrow widths and marquee fallbacks.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

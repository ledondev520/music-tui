# Proposal: optimize-centered-overlay-padding

## Why

`renderScrollableOverlayLazy` centres the rendered overlay box by calling
`strings.Repeat("\n", topPad)` and `centerBlock(box, a.W, a.H-topPad)`.
`centerBlock` re-scans the full box (with ANSI escapes) to measure widths
and rebuilds it with padding.  The box already has a known width from
`renderOverlayBox(all, innerW)` plus the overlay box's border/padding
geometry, so the vertical padding can be appended directly instead of
re-scanning.

## What Changes

- Look at `renderOverlayBox` and `renderScrollableOverlayLazy` to avoid
  the second measurement pass of the centered box where possible; or
  pre-size the final builder in `centerBlock`-style composition.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).

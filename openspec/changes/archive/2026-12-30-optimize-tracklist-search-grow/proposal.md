# Proposal: optimize-tracklist-search-grow

## Why

`renderSharedTrackList` builds its panel with `sb.Grow(innerW*rows + 512)`
before writing the header.  Two header allocations still occur per frame:
`trackListCountText` returns a freshly built string that is then wrapped by
`ansiStyled` and concatenated, and the search-input `Value()`/`TrimSpace`
path allocates on every frame (an `Allocs` source visible in the profile).

## What Changes

- Write the count annotation straight into the header builder: introduce
  `writeTrackCountAnnotated(sb, playPos, total, fg)` that emits the styled
  `"  N tracks"` segment via `writeStyled`/`writeStyledOpen` (TrueColor) or
  plain bytes (Ascii), falling back to `ansiStyled(trackListCountText(...))`
  for quantised profiles and unexpected templates.  Measure the width with
  the same text so all width computations stay identical.
- When the header line fits, assemble it in one pass using the writer; the
  fallback path keeps the existing `clipToWidth` code.

## Impact

- No user-visible change; identical header bytes across profiles.
- Pure implementation optimisation (`skip_specs: true`).

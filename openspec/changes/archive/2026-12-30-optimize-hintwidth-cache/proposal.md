# Proposal: optimize-hintwidth-cache

## Why

`renderStatusBar` calls `hintWidth(h)` (which calls `strWidth` on the key
and label) multiple times per frame: once for the pinned width sum, once in
`dropShortHints` for the total, then in the final guard loop for the total
and again for the dropped chip.  `keyHint` is small and its key/label are
short strings; caching the computed width in the struct or precomputing
widths once per frame avoids repeated `strWidth` calls.

## What Changes

- Add `w int` to `keyHint` populated when created (in `hintFor`), and have
  `hintWidth` return the cached `w` when non-zero (fallback computes for
  hand-built hints in tests).

## Impact

- No user-visible change.
- Pure implementation optimisation (`skip_specs: true`).

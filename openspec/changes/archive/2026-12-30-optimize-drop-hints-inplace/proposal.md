# Proposal: optimize-drop-hints-inplace

## Why

`dropShortHints` copies `hints` into a fresh `[]keyHint` slice with
`append([]keyHint(nil), hints...)` when the total exceeds `available`, and
then removes entries with `append(kept[:drop], kept[drop+1:]...)`.  In
practice the hints slice is the App's reusable `hintsScratch` buffer, so the
copy can be skipped: compact in place and return `hints[:n]`.

## What Changes

- Rewrite `dropShortHints` to filter in place on the slice (callers pass
  a scratch-backed slice) computing the kept set backwards; remove the
  extra slice allocation.

## Impact

- No user-visible change; same order and set kept.
- Pure implementation optimisation (`skip_specs: true`).

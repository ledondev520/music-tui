# Proposal: optimize-lossless-first-winner

## Why

`applyFormatPreferenceIndices` with `formatPrefLosslessFirst` allocates a
`keep := make([]bool, len(tracks))` slice the size of the whole library for
every filter pass, even when the filtered index list is small, and allocates
one dedup-key string per candidate (`formatDedupKey`).  On a 10k library the
filter pass allocates ~10k key strings plus a 10KB keep slice.

## What Changes

- Use a `map[int]struct{}` or a reused generation slice (`keepGen []uint32`
  with a generation counter) to mark winning positions instead of clearing a
  full-library bool slice each time; mark only the winners.
- Keep dedup semantics identical: first occurrence wins ties; stable order.

## Impact

- No user-visible change.
- Pure implementation optimisation (`skip_specs: true`).

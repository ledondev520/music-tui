# Proposal: optimize-sort-allocations

## Why

`BenchmarkSortByArtistAlbum10K` takes ~12ms and allocates ~30k objects for a
10k-track library.  `SortByArtistAlbum` copies the whole slice into a `sorted`
slice via an index permutation, allocates three helper slices (`keys`, `order`,
`sorted`), and `foldASCII` allocates a builder string per track even when the
text is already lowercase (via `strings.Builder` in a non-fast path) — and
`sort.SliceStable` reflects a comparator closure.

## What Changes

- Sort an index slice with `slices.SortStableFunc` instead of
  `sort.SliceStable` with the reflected swap/less closures.
- Reorder the original slice in place via cycle permutation (or keep one
  scratch slice), removing the extra `sorted` copy.
- Give `foldASCII` a fast path: return `s` directly when it has no uppercase
  ASCII letter (the common case for already-lowercase metadata), avoiding the
  builder entirely.

## Impact

- Capability: library sorting.
- Pure implementation optimisation (`skip_specs: true`); ordering identical
  (locked by existing sort tests).

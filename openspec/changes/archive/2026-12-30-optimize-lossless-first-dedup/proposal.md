# Proposal: optimize-lossless-first-dedup

## Why

`BenchmarkApplyFilter10K/LosslessFirst` is the slowest filter path: every
filtered track builds a heap-allocated lowercase dedup key via a fresh
`strings.Builder` (10k allocations across artist/album/title), looks it up in
a `map[string]entry`, and the final pass iterates a `keep []bool` sized to the
whole library.  `BenchmarkSelectTrackIndices10K/LosslessFirst` shows the same
cost.

## What Changes

- Replace the per-track `strings.Builder` key with a reusable buffer keyed
  into the map via a compact composite lookup that avoids allocating when the
  key is unique: use a `map[string]entry` but build keys into a stack buffer
  (`var kbuf [256]byte`) and convert with `string(kbuf[:n])` only once (one
  allocation instead of a growing builder's multiple grows); for keys longer
  than the buffer fall back to the builder.
- Avoid the library-sized `keep []bool` by recording the winning position in
  the map and marking kept positions in a `map[int]struct{}`?  That allocates
  more.  Better: store entries in a slice and sort by position?  Simplest:
  reuse a scratch `[]bool` on the App across filters (cleared only at winning
  positions), or allocate `keep` sized to `len(tracks)` once per filter (1
  alloc) — the dominant cost is the per-track key allocation.
- Also make `writeLowerASCII` write into a plain `[]byte`/buffer path so the
  key building uses `append` into a stack array, with a single `string(...)`
  conversion at the end.

## Impact

- Capability: TUI search / format preference filtering.
- Pure implementation optimisation (`skip_specs: true`); behaviour identical.

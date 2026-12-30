## Why

`losslessFirstIndices` (used by the "lossless first" format preference)
always allocates an open-addressed hash table sized to the next power of
two ≥ 2n, plus `slots`, `orders`, and `out` slices.  For the common
small-library case (and when every track is a unique key) the current
algorithm allocates ~6 slices.  More importantly, `dedupHash` calls
`t.DisplayArtist()`, `t.DisplayTitle()` which each run `SanitizeDisplayText`
(ASCII fast path is cheap, but on non-ASCII CJK tags it scans twice) and
hashes three strings per track.  A slice-indexed approach cannot avoid the
hash, but the median `slices.Sort(orders)` allocation and the `table`
zeroing dominate small n.

## What Changes

- When `n <= 64` and no duplicate keys exist (common for small filtered
  lists) skip building the hash table and return `idxs` unchanged? That
  would require duplicate detection first — not simpler.
- Instead pre-size `orders` from `slots` capacity using the table directly
  without the intermediate `orders` slice: sort `slots` by order and map
  to `idxs[table[si].order]` in place.

## Impact

- One fewer allocation per call (`orders` slice) and one fewer pass.
- Byte-identical output ordering.

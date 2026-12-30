# Proposal: optimize-split-and-sgr-scan

## Why

Allocation profiles of the normal view show `strings.Split` as the largest
remaining source of small allocations: `sgrLeavesStyle` splits every SGR
parameter list to scan for resets, and `joinVertical`, `joinHorizontalTop`,
`centerLines` and `centerBlock` split blocks into line slices on every frame.
The join helpers also grow their builders without pre-sizing.

## What Changes

- Rewrite `sgrLeavesStyle` as a byte scan over `;`-separated parameters with
  no slice allocation.
- Give `joinHorizontalTop` a fast path for single-line blocks and pre-size
  the join builders; rewrite `joinVertical` as a measure-then-write pass using
  line iteration instead of `strings.Split`.
- Rewrite `centerLines` and `centerBlock` to iterate lines with
  `strings.IndexByte` instead of slicing with `strings.Split`.

## Impact

- Capability: TUI layout helpers.
- Pure implementation optimisation (`skip_specs: true`); outputs stay
  byte-identical (covered by existing equivalence and golden tests).

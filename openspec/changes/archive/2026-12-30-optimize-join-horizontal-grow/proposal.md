# Proposal: optimize-join-horizontal-grow

## Why

`joinHorizontalTop` grows its output builder with `total*height + height`,
where `total` is the sum of the blocks' *widest line* widths and `height` the
block line count.  With ANSI-styled content (wrapped panels) the widest line
is far wider than the average byte length, so the estimate over-allocates
several KB per frame and the buffer still has to grow while writing the
actual bytes.  `strings.Builder.WriteString` shows ~264MB of allocations in
the long `BenchmarkViewNormal10K` profile from that path.

## What Changes

- Size the builder from the sum of the blocks' byte lengths plus one space
  per missing padded cell, capped by line-based estimate, so the buffer
  matches the bytes actually written in the common case.

## Impact

- No user-visible change; identical output.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  unchanged.

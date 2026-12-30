# Design

- Since non-pinned hints are dropped from the end first, walk the slice
  from the back: keep marker, skip non-pinned entries while total >
  available (subtracting `hintWidth`), then compact the retained entries
  into the front in order and return `hints[:n]`.  Note the original keeps
  relative order and drops only non-pinned entries from the highest slot
  downward — equivalent to dropping suffix non-pinned entries in order.
- Callers only read the returned slice, so in-place compaction is safe.

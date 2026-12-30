## Design

- Sort `slots` in place by `table[si].order` (insertion sort for small
  live counts, `slices.SortFunc` otherwise) and write `out[k] =
  idxs[table[slots[k]].order]`.  Remove the `orders` slice.

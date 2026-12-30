# Design

- `sgrLeavesStyle(params, active)`: walk `params`; each empty or "0" parameter
  clears `active`, any other non-empty parameter sets it.  Byte scan mirrors
  `strings.Split(params, ";")` exactly including trailing separators.
- `joinHorizontalTop`: when no block contains '\n', width of each block is its
  strWidth and there is one output row — avoid rows slices and height loops.
- `joinVertical`: first pass computes widest and total line count via
  `strings.IndexByte`; builder is grown to the final byte size; second pass
  writes padded lines without allocating per-block line slices.
- `centerLines`/`centerBlock`: two passes over content with `IndexByte`, no
  `[]int` widths or `[]string` lines.

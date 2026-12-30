# Proposal: optimize-render-normal-direct

## Why

`renderUnclipped` renders the normal view by producing three blocks —
tab bar, body (track list + mini player via `joinHorizontalTop`) and
status bar — and then calling `joinVerticalLeft(tab, body, status)`.
`joinVertical` scans every line of all three blocks with `strWidth`,
computes widths, then allocates a new builder and copies every byte of
tab, body and status into it.  In the common TrueColor/Ascii case the tab
bar and status bar are each padded to exactly `a.W` columns and the body
is already the joined panel pair of the same height, so the vertical join
only needs to concatenate them with newlines.

## What Changes

- Add a fast path in `renderUnclipped` for `topPad == 0`: when `tab` and
  `status` are single-line blocks of width `a.W` and `body` is non-empty
  multi-line already `a.W` wide, write `tab + "\n" + body + "\n" +
  status` into one pre-sized builder.
- Verify equivalence (width and height) before taking the fast path by
  measuring each block's lines with `strWidth` (cheap, ASCII fast path);
  fall back to `joinVerticalLeft` otherwise.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).

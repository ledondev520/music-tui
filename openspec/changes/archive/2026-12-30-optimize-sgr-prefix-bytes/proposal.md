# Proposal: optimize-sgr-prefix-bytes

## Why

Every styled track row, status chip and overlay row calls
`writeStyledOpen`, which writes the SGR prefix piecewise with up to ten
builder calls (ESC `[`, parameters, digits via `writeUint8`, `m`).  In
the frame profile the builder-growth and per-call overhead around these
prefixes is measurable next to the actual text.  A single formatted
`[]byte` buffer using a small `appendHexColor` helper can cut calls per
prefix without changing a byte.

## What Changes

- Add a small `appendSGRColor(dst []byte, code string, hex string)` helper
  and rewrite `writeStyledOpen` to build the prefix in a stack `[48]byte`
  buffer and write it once.
- Keep the exact same byte sequence for all fg/bg/bold combinations
  (verified by existing golden and style tests).

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).

# Proposal: optimize-sgr-color-direct-write

## Why

`writeHexColor` still emits each channel piecewise through `writeUint8`
(eight-plus builder calls per colour), and `appendSGRColor` duplicates
its logic.  `writeHexColor` is used by `ansiStyled` on the TrueColor path
and by the settings-row background writer, so routing it through
`appendSGRColor` makes the two consistent and cheaper.

## What Changes

- Rewrite `writeHexColor` to delegate to `appendSGRColor` using a stack
  buffer and a single `b.Write`.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).

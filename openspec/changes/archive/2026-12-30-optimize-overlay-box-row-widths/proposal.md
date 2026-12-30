# Proposal: optimize-overlay-box-row-widths

## Why

`renderOverlayBoxSized` measures every overlay row with `strWidth` twice
— once to find the widest row and again while writing padding — and
allocates a blank-row string with `strings.Repeat`.  Overlay rendering is
called on every frame while help, info, settings and queue overlays are
open; row widths fit in a stack buffer like other join helpers.

## What Changes

- Record each row's width in a stack `[64]int` buffer during the first
  pass and reuse it in the write pass (falling back to `strWidth` for
  very large overlays).
- Write the blank padding rows with `writeSpaces` instead of building a
  `strings.Repeat` string.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).

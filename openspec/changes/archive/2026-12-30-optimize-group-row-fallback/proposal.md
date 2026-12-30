# Proposal: optimize-group-row-fallback

## Why

`renderGroupList`'s fallback branch (titles wider than the middle column
or non-simple count templates) still concatenates `title + " · " + sub`,
`fitWidth(mid, midAvail)`, `fmt.Sprintf(countTmpl, ...)` through
`fitWidthLeft`, then combines `iconCol + mid + countStr` and styles it with
`ansiStyled`.  The simple-count case can use `writeFitWidthLeftRow` and
`writeStyledText` to avoid the `fmt.Sprintf` and the styled concatenation.

## What Changes

- In the fallback branch, when `countSimple`, write the right column with
  `writeFitWidthLeftRow` into a per-row builder instead of
  `fitWidthLeft(fmt.Sprintf(...))`, and append the row through
  `writeStyledText` + newline (TrueColor/Ascii direct segment, quantised
  fallback).
- Keep the `fmt.Sprintf` path for non-simple templates.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).

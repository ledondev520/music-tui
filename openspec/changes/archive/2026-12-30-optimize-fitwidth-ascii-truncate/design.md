# Design

- In `fitWidth`: if `sw > w` and `w > 1` and `isPrintableASCII(s)`,
  `cut = s[:w-1] + "…"`; its display width is exactly `w`, so return
  `cut` directly (no second `strWidth` or padding).
- In `fitWidthLeft`: same `cut`, returned directly since width == w.
- `w == 1` remains `"…"` as before.

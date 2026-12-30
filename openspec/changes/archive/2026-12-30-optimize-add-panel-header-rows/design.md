# Design

- TrueColor emits `writeStyledOpen(lavender, bold)` + header text + reset
  then `writeStyledOpen(overlay0)` + "  " + back hint + reset; Ascii emits
  the plain pieces.  If the assembled row is wider than `innerW`, rebuild
  the legacy clipped string.
- Search row: TrueColor emits `writeStyledOpen(yellow, bold)` + search
  icon + space + reset + `addInput.View()`; Ascii plain; overflow falls
  back to `clipToWidth(prompt + view, innerW)`.
- Equivalence covered by the existing golden/golden-like render tests and
  new test comparing against the legacy row construction.

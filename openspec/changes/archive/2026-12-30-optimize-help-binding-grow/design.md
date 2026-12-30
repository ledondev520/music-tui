# Design

- `rb.Grow(2 + chipW + pad + 2 + len(action) + len(h.key) + 64)` in
  `renderBinding` so both TrueColor SGR prefixes/resets and text fit in the
  first allocation; Ascii rows simply over-reserve harmlessly.

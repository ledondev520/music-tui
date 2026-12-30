# Design

- `keyHint` gains `w int`; `hintFor` sets `w: 1 + strWidth(key) + 1 + 1 +
  strWidth(label) + 1` (same formula as `hintWidth`).  `hintWidth` returns
  `h.w` when `h.w > 0`, otherwise computes the formula so structs built
  directly in tests keep working.

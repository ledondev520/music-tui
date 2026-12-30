# Design

- On the overflow path build/reuse the MaxWidth style and call
  `clipStyle.Render(s)` directly.  `clipOverlayRow` is unchanged and still
  covered by its test.

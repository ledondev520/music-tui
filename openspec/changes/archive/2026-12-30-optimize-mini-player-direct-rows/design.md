# Design

- New fast path: `profile` must be TrueColor or Ascii, `w >= 4`, and the
  meta marquee must be writable directly with `writeMarqueeCentered(&content,
  a.mqMeta, w-2, w, subtext0)`.  Any other case returns
  `buildMiniPlayerContentLegacy(w, h)`.
- Row order: cover (`writeCenteredBlock`), blank, title
  (`writeCenteredGradientText` centred in `w` directly — equivalent to
  centring in `w-2` and then adding one column each side), meta, blank,
  `" " + dividerRow(w-2) + " "`, lyric (`writeCenterLines`), divider, blank,
  `writeCenteredProgressBar(&content, w-4, w, pct)`, `writeCenteredTimePair`,
  blank, controls.
- `writeControls(sb, w) bool`: computes the 11/13 control parts and their
  total width; on TrueColor/Ascii with `textW <= w` writes left padding, the
  styled segment and right padding directly and returns true.  On the
  fallback path (`textW > w` or quantised profiles) returns false;
  `buildControls` then uses `writeCenterLines` as before.
- Equivalence test compares the new content with the legacy implementation
  for both profiles and a range of widths/heights and track states; golden
  snapshots cover the rendered mini player.

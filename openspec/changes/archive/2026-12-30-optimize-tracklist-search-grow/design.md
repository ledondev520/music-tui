# Design

- Add `trackListCountWidth(playPos, total) int` to compute the annotation's
  display width without allocating (digits of playPos+1 / total plus the
  template prefix/suffix widths, or `strWidth` fallback for odd templates).
- In the fitting branch (no playStatus):
  - write `title`, then the count segment via the writer, then `filterChip`,
    then `rightAnnotation`.
- Keep the clipped branch unchanged (it concatenates strings).
- `strWidth(countText)` checks in the playStatus branch keep using the
  string path, which is only exercised when the mini player is collapsed.
- Note: the no-playStatus path is the common local view; the string
  `countText` is still built for the collapsed-status width calculation only
  when needed.

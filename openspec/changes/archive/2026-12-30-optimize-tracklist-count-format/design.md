# Design

- `writeTrackCount(b *strings.Builder, tmpl string, total int, playPos int)`:
  - `playPos >= 0`: template must be `"%d/%d"` with a single `%` pair; parse
    its prefix/suffix around the two `%d` placeholders via `splitTwoCountTemplate`;
    write the leading two spaces, prefix, `playPos+1`, middle, `total`,
    suffix.
  - otherwise `splitCountTemplate(tmpl)` gives pre/suf around one `%d`;
    write `"  " + pre + total + suf`.
  - on any unexpected template fall back to `fmt.Sprintf` with the same
    strings as today.
- Replace the two `fmt.Sprintf` calls in `renderSharedTrackList` and the
  `ansiStyled(countText, ...)` with `writeStyled` on the built parts so no
  `"  "` concatenation string is made.  Keep the `strWidth(countText)` calls
  using the same measured width as before.

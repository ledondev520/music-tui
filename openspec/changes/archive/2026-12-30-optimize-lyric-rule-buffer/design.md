# Design

- `gradientTextBg` already grows `len(s) * 40`.
- `renderActiveLyricLine`: `sb.Grow(w + len(leftRule) + len(rightRule) + 64)`
  and simplify `rule := strings.Repeat("─", ruleLen)` reuse.
- `renderBrowseCursorLine` builds into a builder; include `len(leftRule)+len(rightRule)`
  in its Grow.
- Keep `gradientText` allocation profile identical.

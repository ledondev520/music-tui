# Design

- `writeStyled(b *strings.Builder, fg, bg string, bold bool, parts ...string)`
  emits the same bytes as `ansiStyled(strings.Join(parts, ""), fg, bg, bold)`
  without building the joined string first.  In Ascii profile it writes the
  parts plain; in TrueColor it writes the SGR prefix inline; other profiles
  fall back to `ansiStyled` over a joined string.
- Row parts: for playing rows the icon and right column are already styled
  with `fgColorBold*` / `fgColorBoldBg`, so the outer row style only wraps the
  middle column in those cases.  Verified against `styleTrackRow*.Render`.
- Divider: cache `ansiStyled(strings.Repeat("─", w), surface1, "", false)` in
  a `sync.Map` keyed by profile+width, like `borderEdgeCache`.

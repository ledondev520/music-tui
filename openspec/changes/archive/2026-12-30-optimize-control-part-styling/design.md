# Design

- Add `styledIcon(text, fg string, bold bool) string` helper that computes
  `ansiStyled` equivalents directly for TrueColor/Ascii:
  TrueColor returns `writeStyledOpen` bytes + text + reset in one builder;
  Ascii returns `text`; others call `ansiStyled`.
- Use it for the mode icon and filled-heart icon in `controlBarParts`.

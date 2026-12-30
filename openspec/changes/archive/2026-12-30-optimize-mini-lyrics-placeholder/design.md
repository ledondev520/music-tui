# Design

- Replace `spinner := ansiStyled(lyricsLoadingText(), overlay1, "", false)`
  and `placeholder := ansiStyled(T("no_lyrics"), overlay1, "", false)` in
  the mini lyrics paths with strings built through `writeStyledText(&b,
  overlay1, false, ...)` where the profile is TrueColor/Ascii (falling back
  to `ansiStyled` otherwise) — note `writeStyledText` already handles all
  profiles identically.
- Keep `centerBlock` unchanged; the helper reuses the shared writer.

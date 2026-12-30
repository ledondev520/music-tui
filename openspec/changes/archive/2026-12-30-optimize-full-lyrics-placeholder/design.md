# Design

- Replace `ansiStyled(lyricsLoadingText(), overlay1, "", false)` with
  `styledRow(lyricsLoadingText(), overlay1)` and the two placeholder lines
  with `styledRow(T("no_lyrics"), overlay1)` / `styledRow(T("lyrics_hint_lrc"),
  overlay0)` in `renderFullLyrics`.

# Design

- `currentLyricPreview` only returns `lyricsNoneText()` in the default
  branch.  Add `writeLyricPreview(sb, ...)` or detect the no-lyrics state
  before calling it: when `!a.lyricsLoading && a.activeIdx < 0 && len(a.lines) == 0`,
  write the icon prefix and label straight into the mini content builder
  after centring.
- The icon prefix from `iconWithSpace(iconLyrics())` and `T("no_lyrics")`
  are short; the direct builder can write `writeCenterLines` over the
  concatenation only if needed.  To keep output identical, write:
  left padding computed from `strWidth(icon)+1+strWidth(label)` (when icon
  non-empty) and then the two strings (or the label alone), styled like
  the lyric line.
- Alternatively cache `lyricsNoneText()` in App keyed by language/icon set
  (like `searchPromptWidth`) — simplest and keeps every caller shared.

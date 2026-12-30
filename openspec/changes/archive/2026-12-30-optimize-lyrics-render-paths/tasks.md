## 1. Implementation

- [x] 1.1 Replace `lyricStyleForDistance` style table with colour/bold lookup and use `centerLines` in `renderLyricsScroll` / `renderLyricsPlain`.
- [x] 1.2 Replace active/browse decoration style renders with `ansiStyled`/`centerLines`.
- [x] 1.3 Remove unused lyric lipgloss styles from `render.go`.

## 2. Verification

- [x] 2.1 Add equivalence test for the distance colour/bold mapping against the old lipgloss table.
- [x] 2.2 Golden tests byte-identical; full gate suite; benchmarks improved.

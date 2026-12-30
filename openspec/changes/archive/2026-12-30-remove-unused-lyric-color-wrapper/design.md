# Design

- Delete `lyricColorForDistance` from `internal/tui/render_lyrics.go`;
  `lyricColourForDistance` remains the single implementation and is still
  exercised by the centring tests and benchmarks.

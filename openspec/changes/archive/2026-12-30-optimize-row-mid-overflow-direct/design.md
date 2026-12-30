# Design

- Replace `b.WriteString(fitWidth(rowMidText(t), w))` with a local
  builder writing album/artist/title with the same " · " separators, then
  `b.WriteString(fitWidth(raw.String(), w))`. Same bytes as rowMidText.

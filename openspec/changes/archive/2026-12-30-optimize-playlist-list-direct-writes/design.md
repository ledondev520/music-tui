# Design

- Replace `fitWidth(a.playlistDisplayName(pl), midAvail)` in the loop
  with an inline fit: measure the name once; if it fits, write it and pad
  with `writeSpaces` directly into the row builder; otherwise keep the
  `fitWidth` truncation/ellipsis path.

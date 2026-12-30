# Design

- When `topPad == 0` and `blockLinesWidth(body, a.W)` holds, the single
  non-full-width block is the status row. If its width `sw <= a.W`, append
  `body + "\n" + status` and then `a.W - sw` plain spaces directly (the
  same trailing fill `joinVerticalLeft` would add after the status reset),
  avoiding a per-line scan of the whole body. Wider or non-full-width
  bodies keep the generic `joinVerticalLeft` path.
- The frame is marked `frameWidthSafe` so `render` skips `clipToTerminal`.

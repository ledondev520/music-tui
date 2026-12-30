# Design

- Helper `isPrintableASCII(s)` scans bytes; if true, `colSlice` returns
  the direct slice when the range is in bounds (it is: `loopBuf` doubles
  the text and callers pass width ≤ text width).  If the range would
  exceed `len(s)` or a byte is not printable ASCII, fall through to the
  existing grapheme path (which also handles padding).

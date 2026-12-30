# Design

- `var buf [32]byte; p := appendSGRColor(buf[:0], prefix, hex); b.Write(p)`.
- `appendSGRColor` already matches the `strings.TrimPrefix` + default
  "ffffff" + float-roundtrip quantisation of `writeHexColor`.

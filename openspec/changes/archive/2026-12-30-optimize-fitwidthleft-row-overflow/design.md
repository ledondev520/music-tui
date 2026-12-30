# Design

- Use a stack `[64]byte` buffer with `appendIntBytes` helper; fall back to
  `fmt.Sprintf` only when `pre + digits + suf` exceeds 64 bytes.
- Add `appendIntBytes(dst []byte, n int) []byte` next to `writeIntBytes`.

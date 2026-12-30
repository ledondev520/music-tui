# Design

- `appendLowerASCII(dst []byte, s string) []byte`: appends the ASCII-lowercased
  s to dst (falling back to `strings.ToLower` for non-ASCII).  Keys are built
  into `var kbuf [256]byte`, `n := len(appendLowerASCII...)`, then
  `string(kbuf[:n])` — one allocation per unique track text instead of a
  builder grow.  Longer keys use a heap-grown `[]byte`.
- `applyFormatPreferenceIndices` keeps the entry map semantics (first seen
  position wins unless a strictly higher quality is found later) and the final
  ordering pass.  Replace `keep := make([]bool, len(tracks))` with a compact
  `winnerAt` marking over a slice of len(tracks) — already one alloc; keep as
  is.
- `applyFormatPreference` (non-index variant) uses the same key helper.
- Equivalence test compares the new implementation against the previous
  builder-based key and winner selection over a generated matrix of duplicate
  formats.

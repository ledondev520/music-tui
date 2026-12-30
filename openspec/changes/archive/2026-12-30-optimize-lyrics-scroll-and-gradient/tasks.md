## 1. Implementation

- [x] 1.1 Avoid per-row newline concatenation in renderLyricsScroll.
- [x] 1.2 Remove stray stops allocation and non-ASCII string(r) in gradientTextBg.
- [x] 1.3 Add writeCenterLines variant used by renderLyricsScroll.

## 2. Verification

- [x] 2.1 Golden snapshots unchanged and lyric centring equivalence tests pass.
- [x] 2.2 Full gate suite; benchmark comparison.

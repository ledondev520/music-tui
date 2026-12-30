## 1. Implementation

- [x] 1.1 Add `writeStyled` helper and use it for track-list rows instead of concatenating `line` first.
- [x] 1.2 Cache the styled header divider row by width.
- [x] 1.3 Avoid per-frame `strings.Repeat` in header divider construction.

## 2. Verification

- [x] 2.1 Add equivalence test for `writeStyled` vs `ansiStyled` across profiles.
- [x] 2.2 Golden snapshots unchanged; full gate suite; benchmark comparison.

## 1. Implementation

- [x] 1.1 Add `writeStyledOpen` helper and refactor `writeStyled` to use it.
- [x] 1.2 Rewrite `renderStatusBar` to build one buffer (TrueColor/Ascii direct, others fallback).
- [x] 1.3 Rewrite `renderTabBar` to write tabs into one builder and pad in place.

## 2. Verification

- [x] 2.1 Golden snapshots byte-identical; equivalence test across colour profiles.
- [x] 2.2 Full gate suite; benchmark comparison.

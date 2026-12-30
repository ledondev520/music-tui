## 1. Implementation

- [x] 1.1 Build queue overlay rows in one builder without Sprintf/padRight.
- [x] 1.2 Pre-size overlay slices and skip hint copy when no indicator.
- [x] 1.3 Fix selected-row foreground colour (content string was passed as colour).

## 2. Verification

- [x] 2.1 Golden snapshots unchanged; equivalence test across profiles.
- [x] 2.2 Full gate suite; benchmark comparison.

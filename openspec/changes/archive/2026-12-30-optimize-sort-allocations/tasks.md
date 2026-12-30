## 1. Implementation

- [x] 1.1 Add uppercase-free fast path to `foldASCII`.
- [x] 1.2 Switch to `slices.SortStableFunc` and in-place permutation.
- [x] 1.3 Add `sortKeyCompare` used by the stable sort.

## 2. Verification

- [x] 2.1 Existing sort tests and SQL-order equivalence tests pass.
- [x] 2.2 Full gate suite; benchmark comparison.

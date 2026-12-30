## 1. Implementation

- [x] 1.1 Rewrite `sgrLeavesStyle` as a byte scan.
- [x] 1.2 Add single-line fast path and builder pre-sizing to `joinHorizontalTop`.
- [x] 1.3 Rewrite `joinVertical` without `strings.Split`.
- [x] 1.4 Rewrite `centerLines` and `centerBlock` without `strings.Split`.

## 2. Verification

- [x] 2.1 Existing equivalence tests plus a new `sgrLeavesStyle` exhaustive comparison pass.
- [x] 2.2 Golden snapshots unchanged; full gate suite; benchmark comparison.

# Tasks: optimize-join-horizontal-grow

## 1. Implementation

- [x] 1.1 Grow `joinHorizontalTop` output from actual block byte lengths plus padding budget; use `writeSpaces` in the single-line path.

## 2. Verification

- [x] 2.1 Full gate suite passed (`golangci-lint` 0 issues); join equivalence tests and goldens unchanged.
- [x] 2.2 `BenchmarkViewNormal10K`: 44 -> 43 allocs/op, ~55.7KB -> ~50.9KB/op.

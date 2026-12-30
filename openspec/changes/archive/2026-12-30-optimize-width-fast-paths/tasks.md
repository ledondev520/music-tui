# Tasks: optimize-width-fast-paths

## 1. Implementation

- [x] 1.1 Extend verified narrow rune fast path with dingbats, geometric shapes and supplemental arrows.
- [x] 1.2 Use stack buffers for per-block arrays in `joinHorizontalTop`.

## 2. Verification

- [x] 2.1 Full gate suite passed (`golangci-lint` 0 issues); exhaustive width equivalence tests pass.
- [x] 2.2 `BenchmarkViewNormal10K` holds 47 allocs/op; no golden changes.

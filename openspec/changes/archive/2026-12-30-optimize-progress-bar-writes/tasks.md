# Tasks: optimize-progress-bar-writes

## 1. Implementation

- [x] 1.1 Implement direct progress bar rendering equivalent to `progress.Model.ViewAs`.
- [x] 1.2 Add equivalence tests for gradient fill/empty cells across widths and profiles.

## 2. Verification

- [x] 2.1 Full gate suite passed (`golangci-lint` 0 issues); goldens unchanged.
- [x] 2.2 Benchmarks (`benchTracks10K` Ascii profile): `ViewNormal10K` 61 -> 58 allocs/op, `ViewFullscreen10K` 59 -> 56 allocs/op.

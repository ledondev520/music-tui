# Tasks: optimize-track-list-builder-prewrite

## 1. Implementation

- [x] 1.1 Pre-grow the shared track-list builder.
- [x] 1.2 Cache the static library header title per language/profile/icon set.

## 2. Verification

- [x] 2.1 Full gate suite passed (`golangci-lint` 0 issues); goldens unchanged.
- [x] 2.2 `BenchmarkViewNormal10K`: 54 -> 47 allocs/op, ~60.7KB -> ~56.6KB/op.

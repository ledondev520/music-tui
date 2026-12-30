# Tasks: optimize-group-builder-grow

## 1. Implementation

- [x] 1.1 Pre-grow group list builder from panel width and visible rows.

## 2. Verification

- [x] 2.1 Full gate suite passed (`golangci-lint` 0 issues); goldens unchanged.
- [x] 2.2 `BenchmarkRenderGroupList10K`: 13 -> 9 allocs/op, ~16.8KB -> ~12.3KB/op.

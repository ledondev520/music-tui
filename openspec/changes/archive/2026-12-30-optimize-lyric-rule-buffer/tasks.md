# Tasks: optimize-lyric-rule-buffer

## 1. Implementation

- [x] 1.1 Pre-size lyric row builders with the SGR bytes of both gradient rules.

## 2. Verification

- [x] 2.1 Full gate suite passed (`golangci-lint` 0 issues); goldens unchanged.
- [x] 2.2 `BenchmarkViewFullscreen10K`: 48 -> 46 allocs/op.

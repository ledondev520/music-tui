# Tasks: optimize-nerd-font-plane-width

## 1. Implementation

- [x] 1.1 Accept supplementary private-use planes (U+F0000–U+FFFFD, U+100000–U+10FFFD) in the single-width fast path.

## 2. Verification

- [x] 2.1 Full gate suite passed (`golangci-lint` 0 issues); width equivalence tests and goldens unchanged.
- [x] 2.2 `BenchmarkViewNormal10K` 43 allocs/op, `BenchmarkViewFullscreen10K` 46 allocs/op with fewer fallbacks.

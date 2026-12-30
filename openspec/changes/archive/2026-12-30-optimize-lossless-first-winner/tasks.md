# Tasks: optimize-lossless-first-winner

## 1. Implementation

- [x] 1.1 Replace the per-candidate key map + full-library keep slice in `applyFormatPreferenceIndices` lossless-first path with a compact open-addressed table (folded hash, full-key compare only on hash match) and sorted winner orders.

## 2. Verification

- [x] 2.1 Added `TestLosslessFirstIndicesMatchLegacy` (randomized vs legacy) and empty/single tests; full gate suite passed (`golangci-lint` 0 issues).
- [x] 2.2 `BenchmarkApplyFilter10K/LosslessFirst`: ~3.4ms/10,071 allocs -> ~2.7ms/40 allocs; `BenchmarkSelectTrackIndices10K/LosslessFirst`: ~226 -> 5 allocs.

# Tasks: optimize-centering-padding-writes

## 1. Implementation

- [x] 1.1 Replace `strings.Repeat(" ", n)` padding with `writeSpaces` in render.go centring/joining helpers (`writeCenterLines`, `joinVertical`, `centerBlock`, `centerEmptyLines`).
- [x] 1.2 Build `Marquee.RenderCentered` and lyric rule rows without intermediate concatenations.

## 2. Verification

- [x] 2.1 Full gate suite (gofmt, generate, build, vet, tests, race, lint) passed; golangci-lint 0 issues.
- [x] 2.2 Golden snapshots unchanged; `BenchmarkViewNormal10K` 61 -> 53 allocs/op.

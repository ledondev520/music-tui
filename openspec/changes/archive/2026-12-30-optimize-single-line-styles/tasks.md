## 1. Implementation

- [x] 1.1 Replace single-argument `stylePanelTitle.Render`, `styleTrackMeta.Render`, `styleDivider.Render`, `styleSearchPrompt.Render`, `styleOverlayTitle.Render`, `styleOverlayKey.Render`, `styleOverlayValue.Render`, `styleOverlayMuted.Render` calls with `ansiStyled` in all TUI render files.
- [x] 1.2 Handle the two multi-line panel-title calls (playlist header and add-panel title).
- [x] 1.3 Remove style variables that are no longer referenced.

## 2. Verification

- [x] 2.1 `gofmt -l cmd internal`, `go generate ./...` (no diff), `go build ./...`, `go vet ./...`, `go test ./...`, `go test -race $(go list ./... | grep -v internal/audio)`, `golangci-lint run ./...`, `openspec validate --all --strict`.
- [x] 2.2 Golden render tests byte-identical; benchmarks show allocation and latency reductions.

# Tasks

## 1. 修正注释

- [x] 1.1 `cmd/music-tui/main.go` 包注释改为 local audio files

## 2. 验证

- [x] 2.1 `gofmt -l cmd internal`、`go vet ./...`、`go test ./...`
- [x] 2.2 `openspec validate fix-cli-doc-comment --strict`

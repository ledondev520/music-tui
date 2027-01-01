# Tasks

## 1. 实现

- [x] `internal/tui/clipboard.go` 与 `App.clipboardOut` 字段初始化。
- [x] `internal/tui/keymap.go`、`keys.go`、`i18n.go`：`actionCopyPath` 绑定、处理与文案。

## 2. 测试与文档

- [x] `internal/tui/copy_path_test.go`；刷新 golden help 与 README 生成表。
- [x] 更新 README 功能表、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。

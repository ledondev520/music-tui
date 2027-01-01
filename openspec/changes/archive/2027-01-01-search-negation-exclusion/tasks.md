# Tasks

## 1. 实现

- [x] `internal/library/search.go`：否定词项解析、匹配与 `SearchTermsMatch`。
- [x] `internal/tui/i18n.go`：搜索占位符与帮助文案补充排除语法提示。
- [x] 确认 `internal/store/listening_stats.go`、TUI 与 CLI 调用方自动生效。

## 2. 测试与文档

- [x] `internal/library/search_test.go` 增加否定词项/引号/裸 `-`/子串列表否定用例；TUI/CLI 各加一个端到端否定搜索测试。
- [x] 更新 README、CHANGELOG；刷新 golden help。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。

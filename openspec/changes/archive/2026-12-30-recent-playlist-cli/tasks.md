## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`: 新增 `--list-playlists` 参数、冲突校验、只读列表输出函数与帮助文本。
- [x] 1.2 `cmd/music-tui/main_test.go`: 解析、冲突、输出顺序与空列表用例。

## 2. 验证

- [x] 2.1 `go test ./cmd/music-tui/`；全套门禁（gofmt、build、vet、test、race、golangci-lint）。
- [x] 2.2 README 命令行说明；CHANGELOG；归档；`openspec validate --all --strict`。

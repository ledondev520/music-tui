## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`: `--queue` 参数收集、冲突校验、`runQueueTracks` 与帮助文本。
- [x] 1.2 `cmd/music-tui/main_test.go`: 解析/冲突/成功追加/重复跳过/未知路径与缺失路径用例。

## 2. 验证

- [x] 2.1 gofmt、build、vet、test、race、golangci-lint。
- [x] 2.2 README；CHANGELOG；归档；`openspec validate --all --strict`。

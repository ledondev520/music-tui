## 1. 修复 `cmdPlayNext`

- [x] 1.1 区分当前曲目是否在过滤列表中，不在列表时顺序/循环模式播放首项，单曲列表不误触发结束。
- [x] 1.2 随机模式未找到当前曲目时从洗牌序列首项开始。
- 验证：go test ./internal/tui -run TestPlayNext

## 2. 测试与规格

- [x] 2.1 新增单元测试覆盖顺序/循环/单曲/随机在过滤隐藏与单曲列表下的下一首行为。
- [x] 2.2 更新 CHANGELOG.md [Unreleased] Fixed 条目。
- [x] 2.3 归档并运行 openspec validate --all --strict。
- 验证：gofmt -l cmd internal && go vet ./... && go test ./...

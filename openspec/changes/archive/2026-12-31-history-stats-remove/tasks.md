# Tasks
## 1. 存储与 TUI
- [x] 1.1 新增 `Store.RemovePlayStats` 与 store 测试
- [x] 1.2 注册 `top_played.remove`（`x`）并补 i18n
- [x] 1.3 最常播放浮层实现逐条移除、过滤重算与 5 秒撤销原位恢复
## 2. CLI
- [x] 2.1 新增 `--remove-stats` 旗标、帮助、校验、`--dry-run` 与 `runRemoveStats`
## 3. 文档与测试
- [x] 3.1 新增 TUI 与 CLI 测试；重生成 README 键位表与 golden fixtures；更新 README/CHANGELOG
## 4. 验证
- [x] 4.1 gofmt、go generate、build、vet、test、race、golangci-lint、openspec validate

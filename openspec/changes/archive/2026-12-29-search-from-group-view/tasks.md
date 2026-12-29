## Tasks

- [x] 1. 在 `internal/tui/keymap.go` 为 `actionSearch` 增加 `scopeGroup`，并重新生成 README 键位表。
- [x] 2. 补充分组视图发起搜索的单元测试：`/` 在分组视图解析为 `library.search`，输入查询切到曲目视图，Esc 取消后恢复原分组视图。
- [x] 3. 更新 `openspec/specs` 增量（keybinding-system MODIFIED、library-browsing ADDED），运行 `go generate ./...` 与全套门禁。

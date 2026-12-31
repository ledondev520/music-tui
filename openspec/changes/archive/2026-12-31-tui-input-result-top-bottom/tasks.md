# Tasks
- [x] 1.1 `internal/tui/keymap.go`：为 `nav.top`（`ctrl+g`）与 `nav.bottom`（`ctrl+o`）在 `scopeInputSearch`、`scopeInputAddTracks` 注册绑定。
- [x] 1.2 `keys_search.go`（本地、歌单曲目、歌单列表、队列、最近播放）、`top_played.go`、`keys_playlist.go`（添加曲目）补 `actionNavTop` / `actionNavBottom` 分支；更新 i18n 若需按键提示文案。
- [x] 1.3 键位测试与 README 生成表（`go generate ./...`）同步。
- [x] 2.1 新增测试：各搜索作用域与添加曲目面板解析 `ctrl+g`/`ctrl+o` 到 `nav.top`/`nav.bottom`，调用处理函数后光标跳到首/末行，空结果无操作。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。

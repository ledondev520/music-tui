## 1. 实现

- [x] 1.1 `internal/tui/state.go`: `undoRemove` 增加 `kind`、`order`、`target`、`cursorID` 字段及 `undoKindRemove`/`undoKindOrder` 常量。
- [x] 1.2 `internal/tui/actions_playlist.go`、`context_playlist.go`: `cmdReorderPlaylist`；排序与随机重排统一记录顺序快照并经内存重排持久化；`actionPlaylistUndo` 支持顺序恢复与顺序校验。
- [x] 1.3 `internal/tui/i18n.go`: `playlist_order_restored` 文案；更新 `action_undo` 描述。

## 2. 测试与验证

- [x] 2.1 `internal/tui/playlist_reorder_undo_test.go`: 排序/重排撤销、最新生效、顺序变更/超时/跨歌单过期、过滤态光标、快照覆盖。
- [x] 2.2 刷新帮助 golden 与 README 键位表；全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；CHANGELOG；归档；`openspec validate --all --strict`。

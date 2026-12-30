## 1. Store

- [x] 1.1 `internal/store/playlist.go`: `DeletePlaylist` 返回删除快照；新增 `RestorePlaylist`（同事务重建歌单与曲目顺序，重复 ID 报错，位置夹紧）。
- [x] 1.2 `internal/store/playlist_test.go`: 往返、顺序、位置夹紧与重复 ID 用例。

## 2. TUI

- [x] 2.1 `internal/tui/state.go`、`actions_playlist.go`、`keys_playlist.go`、`keymap.go`、`i18n.go`、`update.go`: 新增 `playlist.undo_delete`（`u`）、5 秒撤销快照与恢复流程。
- [x] 2.2 `internal/tui/playlist_undo_delete_test.go`: 恢复、超时、无快照、再删除失效、过滤态、键位/README 用例。

## 3. 验证

- [x] 3.1 `go generate ./...` 刷新 README 键位表与帮助 golden；全套门禁（gofmt、build、vet、test、race、golangci-lint）。
- [x] 3.2 CHANGELOG；`openspec archive`；`openspec validate --all --strict`。

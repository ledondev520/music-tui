## 1. Library

- [x] 1.1 `internal/library/track.go`、`sort.go`: `AddedAt` 字段、`SortRecentlyAdded`、键与解析、排序比较。
- [x] 1.2 `internal/library/sort_order_test.go`: 新排序与键往返用例。

## 2. Store

- [x] 2.1 `internal/store/db.go`、`playlist.go`、`history.go`: 读取 `added_at` 到 `Track.AddedAt`。
- [x] 2.2 store 测试：`AllTracks` 与 `GetPlaylistTracks` 的 `AddedAt`。

## 3. TUI 与验证

- [x] 3.1 `internal/tui/model.go`、`i18n.go`、README: 排序标签；循环测试。
- [x] 3.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。

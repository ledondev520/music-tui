# 设计

- `cli_common.go`：`writeTrackList(path, tracks, absolute, csv, label)` 保持签名，改为返回 `(unchanged bool, err error)`？为减少调用点扰动，新增 `writeTrackListResult` 内部函数：先生成字节（M3U/CSV），若文件存在且 `os.ReadFile(path)` 字节相等则返回 `unchanged=true` 不写；否则写入。公开包装 `writeTrackList` 保持 `error`，调用点需要区分时使用 `writeTrackListChecked(...) (unchanged bool, err error)`。
- `writeTracksCSV(path, tracks) (bool, error)` 同理；`cli_playlist.go` 中 `runPlaylistTracks` 与 `runExportPlaylist` 直接比较现有文件字节。
- 摘要：unchanged 时 `fmt.Fprintf(stdout, "Unchanged %s (%d tracks)\n", path, len(tracks))`；dry-run 仍 `Would export ...`。
- 更新 `cli_library.go` / `cli_playlist.go` / `cli_history.go` / `cli_queue.go` / `cli_stats.go` 调用点与测试中期望的返回值。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行通用说明。
- 变更记录：`CHANGELOG.md`。

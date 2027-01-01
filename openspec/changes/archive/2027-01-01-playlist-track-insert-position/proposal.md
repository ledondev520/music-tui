## Why

歌单曲目增删目前只能追加到末尾（`--playlist-add` / TUI 添加面板）或移除（`--playlist-remove`），`--move-playlist-track` 只能移动已在歌单中的曲目。用户无法把新曲目插入歌单的指定位置（例如插到某张概念专辑的开头、或按曲目编号放进有序歌单）。`store.AddTrackToPlaylist` 的 `position` 参数实际已被忽略（总是追加到 `MAX(position)+1`）。新增 `--playlist-insert <名称>` 配合 `--track <路径>…` 与 `--to-position <下标>`，并让 `store.AddTrackToPlaylist` 真正按 `position` 插入（事务内后移后续位置）。

## What Changes

- `internal/store/playlist.go`：`AddTrackToPlaylist(playlistID, trackID string, position int)` 改为按 `position` 插入（夹紧到 `[0, n]`，负数或超过当前最大位置时追加到末尾；事务内先 `UPDATE playlist_tracks SET position = position + 1 WHERE playlist_id = ? AND position >= ?` 再插入）；已存在时保持现有跳过语义。
- `cmd/music-tui/cli_args.go`：新增 `--playlist-insert <名称>`（与 `--playlist-add` 归同一类模式，可配合 `--track <路径>…`（至少一条）与 `--to-position <下标>`（必填、非负）；`--to-position` 允许列表加入 `--playlist-insert`；帮助行；模式计数与冲突提示；空名称/缺少 `--track`/缺少 `--to-position` 退出 2）。
- `cmd/music-tui/cli_playlist.go`：新增 `runPlaylistInsertTracks(st, name, paths, position, dryRun, stdout, stderr)`：解析路径为曲目 ID，跳过已在歌单的曲目，按参数顺序依次插入到 `position`、`position+1`…（位置随每次插入递增）；打印 `Inserted <N> tracks into <歌单名> at position <position+1>`；`--dry-run` 打印 `Would insert <N> tracks into <歌单名> at position <position+1>`；未知歌单/未知路径退出 1。
- `cmd/music-tui/main.go`：分派。
- 文档与测试：README 命令行行；CHANGELOG；`cmd/music-tui/main_playlist_insert_test.go`；`internal/store/playlist_test.go` 补充 `AddTrackToPlaylist` 按位置插入用例。

## Impact

- Affected specs: playlist-management, cli-launcher
- Affected code: internal/store/playlist.go, cmd/music-tui/cli_args.go, cmd/music-tui/cli_playlist.go, cmd/music-tui/main.go, cmd/music-tui/main_test.go

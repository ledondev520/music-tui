## Context

`AddTrackToPlaylist` 当前忽略 `position` 参数：`SELECT COALESCE(MAX(position)+1, 0)` 后 `INSERT OR IGNORE`。调用方（TUI 添加面板、`cmdAddTrackToPlaylist` 等）传 0 或 count，依赖“已存在则跳过”。`MoveTrackToPosition`、`RemoveTrackFromPlaylist` 保持位置连续。CLI 参数校验集中在 `cli_args.go`（约 1300 行有 `--to-position` 校验）。

## Decisions

1. **Store 语义**：若 `(playlistID, trackID)` 已存在直接返回 nil（保持跳过语义）。否则计算 `n` 为当前有效行数（或 `MAX(position)+1` 兜底），`pos` 夹紧 `[0, n]`；事务内 `UPDATE playlist_tracks SET position = position + 1 WHERE playlist_id = ? AND position >= ?` 后 `INSERT ... VALUES (playlistID, trackID, pos)`。所有既有调用方传 0 的路径（`cmdAddTracksToPlaylist`、添加面板等）改为追加语义需要检查——`cmdAddTrackToPlaylist` 传 `count`；`cmdAddTracksToPlaylist` 传 0 会被改成插到最前，会改变现有行为与测试。为避免破坏既有行为，**不改变 `AddTrackToPlaylist` 语义**，而是新增 `InsertTrackAtPosition(playlistID, trackID string, position int) (bool, error)`（已存在返回 false），TUI 与 CLI 既有追加路径保持原样。
2. **CLI**：`--playlist-insert <name>` 需要 `--track`（≥1）与 `--to-position`；按 `--track` 顺序对 `position+i` 依次调用 `InsertTrackAtPosition`；跳过已存在；输出 `Inserted <N> tracks into <name> at position <position+1>`，dry-run `Would insert ...`。位置越界由 store 夹紧（插入到末尾）。
3. **TUI**：添加面板（`scopeInputAddTracks`）新增动作 `playlist.insert_at_cursor`？不在本轮范围；本轮聚焦 CLI + store API。
4. **测试**：store 测试插入到 0/中间/越界/已存在；CLI 测试解析、dry-run、插入顺序与跳过已存在；README/CHANGELOG。

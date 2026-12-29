## Context

`playlist_tracks` 无外键约束（`PRAGMA foreign_keys` 未开启，表创建时也未声明 REFERENCES）。`GetPlaylistTracks` 用 INNER JOIN 天然过滤孤儿；统计查询未做同样 join。`PruneMissing` 只删除 `tracks` 行。

## Goals / Non-Goals

- Goals：计数与列表口径一致；同步删除曲目时同步清理关联。
- Non-Goals：不改 schema 增加外键（迁移风险）；不改变 `InsertTrackAt` 对未入库 track id 的兼容行为（现有测试 `TestMoveTrackUnknownIDAndEmptyPlaylist` 期望可写入）。

## Decisions

- `GetPlaylists`：`LEFT JOIN playlist_tracks pt ... INNER JOIN tracks t ON t.id = pt.track_id` 不便使用（会过滤空歌单），改为 `COUNT(t.id)` + `LEFT JOIN tracks t ON t.id = pt.track_id`，空歌单/孤儿均计 0。
- `PlaylistTrackCount`：`SELECT COUNT(*) FROM playlist_tracks pt INNER JOIN tracks t ON t.id = pt.track_id WHERE pt.playlist_id = ?`。
- `PruneMissing`：删除曲目后追加 `DELETE FROM playlist_tracks WHERE track_id NOT IN (SELECT id FROM tracks)` 批量清理；在事务外但紧随删除，失败仅返回错误不影响曲目清理？统一返回 first error。实际上 PruneMissing 逐批 DELETE，最后单语句清理孤儿引用即可（无参数绑定上限）。
- 仍保留 `InsertTrackAt` 能插入未入库 ID 的能力（撤销移除时曲目已存在；测试确认语义不变）。

## Risks / Trade-offs

- 若调用方在 track 尚未 Upsert 的情况下向歌单添加曲目并立即查询计数，计为 0；当前 TUI 所有添加路径都来自曲库已有曲目或撤销（曲目仍在库），无影响；单测 `TestGetPlaylistsIncludesTrackCounts` 直接 add `track-a` 未入库，需同步 Upsert 到 tracks 以保持语义对齐——这是测试夹具调整，不改变生产行为。

## Context

`playlist_tracks` 主键是 `(playlist_id, track_id)`，position 无唯一约束。现有操作：
- `MoveTrack`：读出全部 ID 后重写 0..n-1，会消除空洞；
- `InsertTrackAt`：把 `position >= p` 的行整体 +1 后插入，处理越界；
- `AddTrackToPlaylist`：直接写入调用方传入的 position（TUI 传 `PlaylistTrackCount`）。

## Goals / Non-Goals

- Goals：`AddTrackToPlaylist` 无论传入何值，写入的 position 不与现有行冲突；TUI 追加语义为“末尾”。
- Non-Goals：不改表结构、不加唯一索引迁移（历史库可能已有重复）；不修改 TUI 调用参数。

## Decisions

- 在 `AddTrackToPlaylist` 内查询 `SELECT COALESCE(MAX(position) + 1, 0) FROM playlist_tracks WHERE playlist_id = ?`；`MAX(position)+1` 是严格单调的末尾位置。保留参数 `position` 以兼容调用方，但实现固定使用 `MAX+1` 并在注释说明：歌单语义没有“指定位置添加”的调用方（需要指定位置使用 `InsertTrackAt`）。
- 备选方案 A（调用方改用 `MAX+1` 查询）：SQL 分散到 TUI 层，且其他调用点（`cmdCheckFavorite` 等）仍需各自修正；否决。
- 备选方案 B（数据库唯一索引 `(playlist_id, position)`）：历史数据库已有重复时迁移失败，且 `MoveTrack` 临时交换会产生暂时冲突；否决。

## Risks / Trade-offs

- `AddTrackToPlaylist` 的显式 `position` 参数被忽略：代码库所有调用点只在空歌单或末尾传 count；`TestGetPlaylistsIncludesTrackCounts` 传 0/1 仍满足。`InsertTrackAt` 保留精确位置语义。

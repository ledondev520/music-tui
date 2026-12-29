## Context

`playlist_tracks.position` 没有唯一约束，移除会留下空洞；`MoveTrack` 已采用「读出有序 ID → 交换 → 全量重写 0..n」的事务模式。`InsertTrackAt` 当前只做 `UPDATE position = position + 1 WHERE position >= ?` 再插入，在空洞场景下与显示下标错位。

## Goals / Non-Goals

- Goals：`InsertTrackAt(playlistID, trackID, idx)` 的 `idx` 语义为显示下标；插入后顺序稳定、position 归一化为 `0..n`。
- Non-Goals：不改 `AddTrackToPlaylist`（它仍按数学上的末尾追加，不重写空洞）；不改 `MoveTrack`。

## Decisions

- 在 `InsertTrackAt` 事务内调用现有 `orderedTrackIDs(tx, playlistID)`；若目标 ID 已存在直接返回 nil；`idx` 夹紧到 `[0, len(ids)]`；构造新切片插入后在事务内逐行 `UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`（同时处理孤儿 track_id 行，重写后保持顺序）。
- 备选：只把 `position >= idx` 的条件改为查询第 idx 行的 position——空洞与并列仍需额外处理，且做不到归一化；否决。
- 兼容性：TUI 唯一调用方 `cmdInsertTrackAt` 传入的就是显示下标，语义自然一致；测试中「负值归一为 0」「重复插入 no-op」保持不变。

## Risks / Trade-offs

- 大歌单撤销需要重写全部行（N 次 UPDATE），与 `MoveTrack` 同量级；歌单规模为数百到数千曲目时可接受。

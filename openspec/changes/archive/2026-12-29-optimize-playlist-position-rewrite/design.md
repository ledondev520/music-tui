## Context

`MoveTrack` 与 `InsertTrackAt` 读取歌单的 track_id 顺序后，对所有 `len(ids)` 行各调用一次 `tx.Exec` 执行同一条 `UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`，每条语句都要在事务中重新准备。

## Decisions

- 两个方法共用一个 `rewritePositions(tx, playlistID, ids)` 辅助函数：在事务内 `tx.Prepare` 一次更新语句，逐行 `stmt.Exec` 后关闭。
- 仍按 0..n-1 全量写回位置，保持旧实现对删除留下的位置间隙的规整语义，避免行为差异。
- `InsertTrackAt` 的 `INSERT OR IGNORE` 保持不变，随后全量重写只更新既有行。

## Alternatives

- 只交换两行：无法规整历史间隙，会改变既有可观察顺序（`TestInsertTrackAtDisplayIndexWithCoarsePositions` 依赖全量重写），放弃。
- 用 SQL 窗口函数一次性重排：SQLite 版本兼容性与可读性成本更高，收益与 prepared statement 接近，暂不采用。

## Risks

- prepared statement 必须在事务提交前关闭，使用 `defer stmt.Close()`。
- 行为等价由既有测试与新增带间隙测试覆盖。

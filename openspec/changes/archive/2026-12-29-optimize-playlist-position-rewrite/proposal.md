## Why

`MoveTrack` 与 `InsertTrackAt` 在重写歌单位置时，对每一行都在事务里调用一次 `tx.Exec` 重新准备 SQL 语句。歌单越长，重排一次的开销越大；`MoveTrack` 还会把未受影响的整张歌单都重写一遍，尽管只有两个位置发生交换。

## What Changes

- `MoveTrack`：只交换两条受影响记录的位置（两条 `UPDATE`，使用预编译语句），不再全表重写。
- `InsertTrackAt`：在事务内复用一条预编译的 `UPDATE playlist_tracks SET position = ? ...` 语句重写位置，避免逐行重复准备。
- 补充等价性与性能测试：验证移动后位置连续为 0..n-1、结果与旧实现一致；新增 1000 首曲目歌单的 `MoveTrack` / `InsertTrackAt` 基准测试。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/store/playlist.go`、`internal/store/playlist_test.go`
- 不受影响：对外方法签名、数据库模式、TUI 与文档

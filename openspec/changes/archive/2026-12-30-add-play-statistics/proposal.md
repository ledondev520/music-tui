# Proposal: add-play-statistics

## Why

`play_history` 目前只保留每首曲目最近一次播放（去重置顶、上限 200 条），无法回答「听了多少遍」。成熟播放器（iTunes、foobar2000、Clementine）在曲目信息里显示播放次数与最近播放时间。为曲目信息浮层补充播放统计，同时保留最近播放浮层语义不变。

## What Changes

- 存储：新增迁移 v6 表 `track_stats(track_id TEXT PRIMARY KEY, play_count INTEGER NOT NULL DEFAULT 0, last_played_at INTEGER NOT NULL DEFAULT 0)`。每次成功播放（`RecordPlay`/`RecordPlayAt`）在同一事务内 `INSERT ... ON CONFLICT(track_id) DO UPDATE SET play_count = play_count + 1, last_played_at = ?`。`PruneMissing` 同步清理孤儿行；`ClearHistory` 只清 `play_history`，不清除累计统计。
- 查询：`Store.TrackPlayStats(trackID) (PlayStat{PlayCount int, LastPlayedAt time.Time}, error)`，无记录返回零值。
- TUI：曲目信息浮层（`i`）打开时加载当前 `infoTarget` 的统计（通过 `trackStatsLoadedMsg` 异步命令，与 `cmdLoadRecent` 相同的消息模式），在元数据下方展示「播放次数」与「最近播放」（本地化相对时间，复用 `formatRelativePlayedAt`）；无记录时不显示这两行，加载失败/缺失同样不显示。
- 文档：规格 `playback-history` 新增播放统计需求、`playback-control` 修改「播放页展示」补充统计行，CHANGELOG 记录。

### Non-Goals

- 不实现按播放次数排序或最常播放歌单（后续可另行提出）。
- 不统计 8-bit 转换或 Lo-Fi 切换次数，不记录每次播放的明细历史表（仅累计计数与最后时间）。
- 不修改版本号，不改变 `play_history` 表结构。

## Capabilities

### Modified Capabilities

- `playback-history`: 曲目累计播放统计。
- `playback-control`: 曲目信息浮层展示播放统计。

## Impact

- `internal/store/db.go`: 迁移 v6 + prune；`internal/store/history.go`: `TrackPlayStats`/`PlayStat`，`RecordPlayAt` 累加统计；`internal/store/stats.go`（或 history.go）。
- `internal/tui/state.go`：`OverlayState` 加 `infoStats PlayStat` 与 `infoStatsTrackID string`；`model.go` `trackStatsLoadedMsg`；`keys.go` `actionTrackInfo` 触发加载命令；`update.go` 处理消息；`render_overlays.go` 渲染两行。
- 测试：`internal/store/history_test.go`（或新 stats 测试）、`internal/tui/track_stats_test.go`；golden 中 info 无统计不变（fixture 无记录），另加带统计的渲染断言；CHANGELOG。

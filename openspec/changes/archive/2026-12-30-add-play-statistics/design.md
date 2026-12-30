# Design

## 存储

- 迁移 v6（追加，不改旧迁移）：
  ```sql
  CREATE TABLE IF NOT EXISTS track_stats (
    track_id       TEXT PRIMARY KEY,
    play_count     INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0
  );
  CREATE INDEX IF NOT EXISTS idx_track_stats_last ON track_stats(last_played_at DESC);
  ```
- `RecordPlayAt` 事务里增写统计：`played_at <= 0` 时仅在从未有 `last_played_at` 记录时保持 0（避免把未知时间写成 1970），`play_count` 仍自增。语义：每次成功播放计 1 次。
- `PruneMissing` 追加 `DELETE FROM track_stats WHERE track_id NOT IN (SELECT id FROM tracks)`。
- `ClearHistory` 只删 `play_history`；统计表保留（用户清空最近列表不丢累计次数）。规格里明确说明。

## TUI

- 消息 `trackStatsLoadedMsg{trackID string, stats PlayStat}`；命令 `cmdLoadTrackStats(trackID)`。
- `globalAction(actionTrackInfo)`：设置 `overlayInfo` 后返回 `a.cmdLoadTrackStats(t.ID)`（`infoTarget` 为 nil 返回 nil）。
- `OverlayState` 增 `infoStats PlayStat`、`infoStatsTrackID string`；收到消息时若 `msg.trackID == a.infoStatsTrackID` 才写入（丢弃过期结果）。
- 渲染：信息浮层在 `label_format` 之后追加 `label_play_count`（`fmt.Sprintf(T("stats_play_count"), n)` 或直接 `strconv.Itoa`）与 `label_last_played`（`formatRelativePlayedAt(at, time.Now(), lang)`）；`PlayCount == 0` 时两行都不追加。
- 复用 `row(label, value)` 保持对齐与换行。

## 文档

- 行为写 `openspec/specs/playback-history`（新增需求「曲目播放统计」）与 `playback-control`（修改「播放页展示」并保留全部原场景）；`CHANGELOG`。

# Design

## 数据层

- `type RecentEntry struct { Track library.Track; PlayedAt time.Time }` 放在 `internal/store/history.go`。
- `RecentTrackEntries(limit int) ([]RecentEntry, error)`：SQL 与 `RecentTracks` 相同，额外扫描 `MAX(ph.played_at)`（纳秒）转换为 `time.Unix(0, ns)`。`RecentTracks` 委托 `RecentTrackEntries` 并解包 Track，保持现有调用方与测试不变。

## TUI 状态

- `RecentState` 保留 `recentTracks []library.Track`（标题/艺术家/ID 用于导航、收藏、入队、播放）并新增 `recentTimes []time.Time` 平行切片（长度与 tracks 一致，缺省零值）。这样现有大量测试直接设置 `a.recentTracks = goldenTracks()[:3]` 仍然工作，而时间列对零值时间不渲染。
- `recentLoadedMsg` 增加 `entries []store.RecentEntry`；`cmdLoadRecent` 调 `RecentTrackEntries` 并填充 `tracks` 与 `times`；`update.go` 写入两者，清空时都置 nil。
- 相对时间格式化函数 `formatRelativePlayedAt(at, now time.Time, lang Lang) string`：
  - `at.IsZero()` → ""（不显示）。
  - < 60s：`relative_just_now`；< 60m：`relative_minutes_ago`（n 分钟）；< 24h：`relative_hours_ago`；< 48h：`relative_yesterday`；< 7d：`relative_days_ago`（n 天）；≥7d：`relative_date`（"2006-01-02" 本地日期）。
  - 未来时间按 `just now`。
- 渲染：行格式保持「序号 + 标题 · 艺术家」，右侧追加右对齐的时间列（宽度取当帧可见行中最宽时间，内宽不足时优先截断标题侧）。空时间列不占位。

## 文档

- 规格 `playback-history` 修改「最近播放浮层」需求；README 功能表最近播放行补充；golden `recent` 刷新（时间戳为零值时不变，另加一条带时间的渲染单测）。

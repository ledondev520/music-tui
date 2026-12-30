# Proposal: show-recent-played-time

## Why

最近播放浮层只显示「序号 + 标题 · 艺术家」，看不出每首是何时播放的。成熟播放器（Spotify、Apple Music、MusicBee）的最近播放列表会附带相对时间（「刚刚」「5 分钟前」「2 小时前」「昨天」等），帮助用户找回刚听过的曲目。`play_history` 已保存 `played_at`，读取时间戳无需 schema 变更。

## What Changes

- `store.RecentTracks` 保持签名不变（避免波及现有测试）；新增 `store.RecentTrackEntries(limit)`，返回带 `PlayedAt time.Time` 的条目（`RecentEntry{Track, PlayedAt}`）。`RecentTracks` 复用实现。
- 最近播放浮层每行在标题 · 艺术家右侧追加本地化相对时间（同语言中英文：`just now`/`5 min ago`/`2 h ago`/`yesterday`/`3 d ago`，或 `刚刚`/`5 分钟前`/`2 小时前`/`昨天`/`3 天前`）；时间列右对齐，过窄时优先保证标题可见。
- 状态保存：`RecentState` 改为存 `recentItems []RecentEntry`（含播放时间），`recentTracks` 保持兼容视图或改为派生；`recentLoadedMsg` 携带条目。
- 规格：`playback-history` 的最近播放浮层需求补充相对时间展示场景。

### Non-Goals

- 不展示绝对时间（日期/钟点）、不提供按时间段分组标题。
- 不改变历史记录写入、去重、上限、清空逻辑。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-history`: 最近播放浮层展示相对播放时间。

## Impact

- `internal/store/history.go` + `history_test.go`: `RecentEntry`、`RecentTrackEntries`。
- `internal/tui/state.go`、`recent.go`、`update.go`: 条目状态与消息。
- `internal/tui/render_overlays.go`: 相对时间列；`i18n.go`: 文案键。
- 测试：`internal/tui/recent_test.go`/新 `recent_time_test.go`、golden `recent` 刷新；CHANGELOG。

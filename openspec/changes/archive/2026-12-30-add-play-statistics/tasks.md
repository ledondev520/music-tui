## 1. 存储层

- [x] 1.1 `db.go` 迁移 v6 + prune；`history.go` `PlayStat`/`TrackPlayStats`，`RecordPlayAt` 累加统计；`ClearHistory` 不清统计。
- [x] 1.2 `store` 测试：计数累加、去重历史 vs 统计、最近时间、清空历史保留统计、prune 清理统计。

## 2. TUI

- [x] 2.1 `state.go`/`model.go`/`keys.go`/`update.go`: 消息、命令、`actionTrackInfo` 触发加载与过期丢弃。
- [x] 2.2 `render_overlays.go` 信息浮层渲染播放次数与最近播放（i18n 中英文）；`track_stats_test.go` 覆盖显示/无记录/过期消息/Ascii。

## 3. 文档与门禁

- [x] 3.1 规格、CHANGELOG、README 功能表补充；门禁全套 + openspec validate。

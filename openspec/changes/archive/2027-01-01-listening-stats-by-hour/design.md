# Design: listening-stats-by-hour

- 桶结构与星期分布完全同构：`hourBuckets()` 返回 24 个 `ListeningStatsHour`，`Hour` 为 `fmt.Sprintf("%02d", i)`；`emptyListeningStats()` 填充该切片保证 JSON 始终输出数组。
- 在 `AggregateListeningStats` 的播放行循环中，与星期统计同一分支内按 `r.PlayedAt.UTC().Hour()` 累加次数与曲目时长；零时间戳行继续跳过（不计入小时桶但仍计入总次数），与星期分布一致。
- CLI 文本行位置固定在 `Weekday:` 行之后、`Top:` 行之前；JSON 字段 `hours`，条目字段 `hour`、`plays`、`duration_ms`。
- TUI 侧新增 `listeningStatsHourEntries()` / `listeningStatsHourRows()` / `listeningStatsHourName()`（`HH:00`），`listeningStatsHeaderRows()` 增加小时区块行数，`renderListeningStatsOverlay` 在星期区块后渲染 `By hour` 标题与 `renderListeningStatsPair` 行；只渲染有播放的小时，空则不渲染区块。
- 备选方案：把小时合并成 6 个 4 小时时段以缩短浮层——信息损失大且文本/JSON 结构不如 24 桶直观；浮层本就滚动，保留 24 桶。
- 文档：README 收听统计功能行与 `--listening-stats` 行补充小时分布说明；CHANGELOG 记录。

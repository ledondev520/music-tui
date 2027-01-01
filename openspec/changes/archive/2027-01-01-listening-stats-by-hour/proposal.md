# Proposal: listening-stats-by-hour

## Why

收听统计已按 UTC 日期与星期分布统计播放日志，但无法看出一天中什么时候最常听歌。成熟音乐应用（Last.fm、Plex、Spotify Wrapped）都会展示按小时（一天 24 小时）的收听分布，帮助用户看到「深夜听歌」或「通勤时段」等习惯。播放日志已有时间戳，补齐小时分布成本低且与既有星期分布结构对称。

## What Changes

- `store.AggregateListeningStats` / `ListeningStats` 新增 `Hours`（JSON `hours`）：固定 24 项（UTC `00`..`23`，字段 `hour`、`plays`、`duration_ms`）；无时间戳的播放不计入小时分布；`--query` 过滤与时间窗口生效时只统计匹配/窗口内播放；空日志为 24 项全 0。
- `--listening-stats` 文本模式在星期行之后、`Top:` 行之前只输出有播放的小时行 `Hour: <HH><TAB><次数><TAB><时长>`（00 在前）；`--listening-stats-json` 增加 `hours` 数组。
- TUI `8` 收听统计浮层在 `By weekday` 区块之后、`Top tracks` 之前渲染 `By hour` 区块（仅列有播放的小时，显示 `HH:00`、次数与时长），`/` 过滤与 `d` 时间窗口同步重算，行数计入浮层滚动。

## Capabilities

- `cli-launcher`：新增「收听统计小时分布」需求。
- `playback-history`：新增「收听统计浮层小时分布区块」需求。

## Non-Goals

- 不改变日期/星期/连续天数/排行统计。
- 不做本地时区转换（与全项目一致按 UTC）。

## Impact

- `internal/store/listening_stats.go`、`cmd/music-tui/cli_stats.go`、`internal/tui/listening_stats.go`、`internal/tui/render_listening_stats.go`、`internal/tui/i18n.go`、`README.md`、测试与规格。

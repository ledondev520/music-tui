# Proposal: listening-stats-top-genres

## Why

收听统计已按播放日志给出最常播放曲目、艺术家与专辑排行。成熟音乐应用（Last.fm、Plex、Spotify Wrapped）还会给出曲风（genre）排行，让用户看到自己常听哪类音乐。曲目已保存 `Genre` 标签，但目前只在曲目信息与搜索 `g:` 中使用，尚未进入收听统计。

## What Changes

- `store.AggregateListeningStats` / `ListeningStats` 增加 `TopGenres`（JSON `top_genres`）：按播放次数降序的前 5 个曲风，曲风名取自 `Track.Genre`（清理控制字符并去首尾空白），同名（忽略大小写）合并，空曲风不计入。
- `--listening-stats` 在 `Top album:` 行之后输出 `Top genre: <曲风><TAB><次数>` 行；`--listening-stats-json` 增加 `top_genres` 数组（字段 `genre`、`plays`，无排行时为 `[]`）。
- TUI `8` 收听统计浮层在 `Top albums` 区块之后渲染 `Top genres` 区块（编号行 `<曲风>` 与播放次数），`/` 过滤与 `d` 时间窗口同步重算，行数计入滚动。

## Capabilities

- `cli-launcher`：新增「收听统计曲风排行」需求。
- `playback-history`：新增「收听统计浮层曲风区块」需求。

## Non-Goals

- 不按多值/分隔符拆分复合曲风标签（如 `Rock; Pop`）：整个标签作为一个曲风名合并。
- 不新增导出模式、不改动现有排行、每日/星期统计或连续天数。

## Impact

- `internal/store/listening_stats.go`、`cmd/music-tui/cli_stats.go`、`internal/tui/listening_stats.go`、`internal/tui/render_listening_stats.go`、`internal/tui/i18n.go`、`README.md`、相关测试与规格。

# Proposal: 最近播放 / 最常播放命令行排序

## Why

TUI 的最近播放与最常播放浮层支持按标题/艺术家/专辑/格式/年份/时长排序（`replay.sort` / `top_played.sort`），命令行的 `--history` / `--history-json` / `--top-played` / `--top-played-json` 却只能按默认顺序输出，脚本无法按相同字段查看。另 `--list-playlists` 拥有文本与 JSON 两种变体，而最近播放 / 最常播放也已是文本 + JSON，排序旗标可直接复用到四个模式。

## What Changes

- 新增可重复的 `--sort-by-field <字段>`（不改变既有 `--sort-by` 用于 `--sort-playlist` 的含义）：仅配合 `--history`、`--history-json`、`--top-played`、`--top-played-json` 使用，字段取值 `title`、`artist`、`album`、`format`、`year`、`duration`，按与 TUI 浮层相同的比较规则稳定排序（字段相同保持原顺序：最近播放最新在前 / 最常播放次数降序）。`--export-out` 导出 M3U 时使用排序后的顺序。
- 未提供 `--sort-by-field` 时行为与现状完全一致。非法字段、缺少对应主模式或与其他模式同用时报错退出 2。
- 帮助（History & stats 组）、README 与测试更新。

## Capabilities

- `cli-launcher`: 新增历史与统计命令行排序选项要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 不改变数据库、持久化顺序或 TUI 行为。

## Non-Goals

- 不支持多字段组合排序或升降序切换。
- 不改动 `--sort-by`（歌单排序）。

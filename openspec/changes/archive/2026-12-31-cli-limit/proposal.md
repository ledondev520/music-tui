# Proposal: 历史与最常播放命令行支持 --limit

## Why

`--history` / `--history-json` 最多返回 200 条（`PlayHistoryLimit`），`--top-played` / `--top-played-json` 最多 50 条，且无法限制更少。脚本想“最近播放的 10 首”或“播放最多的 5 首”时只能自己截断输出，而 `--export-out` 导出的 M3U 始终是全部条目。成熟 CLI（`git log -n`、`docker ps --last`、`fd --max-results`）提供 `--limit`/`-n` 限制条数。

## What Changes

- 新增 `--limit <N>`（整数）修饰旗标，仅配合 `--history`、`--history-json`、`--top-played`、`--top-played-json` 使用：只输出排序后的前 N 条（N > 0）；N ≤ 0 或非法值按参数错误退出 2。`--export-out` 与 `--limit` 同用时导出前 N 条（与输出一致）。
- 与 `--sort-by-field` 关系：先排序再截断（与用户直觉一致），两者可同时使用。
- 未提供 `--limit` 时行为不变（最近播放最多 200 条、最常播放最多 50 条）。
- 帮助（History & stats 组）、README 与测试更新。

## Capabilities

- `cli-launcher`: 新增历史与最常播放命令行条数限制要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 现有 `runHistory` / `runTopPlayed` / `runHistoryJSON` / `runTopPlayedJSON` 增加 limit 参数（0 表示不限，使用存储默认上限）。

## Non-Goals

- 不支持分页 offset。
- 不改变存储层默认上限。

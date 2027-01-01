# 为最近播放/最常播放浮层与历史统计命令行补全曲风排序

## Why

本地曲库排序（第 539 轮）与歌单/队列 `--sort-by` 已支持按曲风（`genre`）排序，但最近播放浮层、最常播放浮层的 `o` 循环排序以及 `--history` / `--top-played` 的 `--sort-by-field` 仍缺少曲风字段；同时 `--completion` 的 `--sort-by` 取值候选漏掉了 `genre`。用户无法按曲风回顾最近或最常听的曲目，命令行补全也不完整。

## What Changes

- 最近播放浮层 `replay.sort` 与最常播放浮层 `top_played.sort` 的排序循环在「时长」之后新增「曲风」：按曲风名（清理控制字符后大小写不敏感 ASCII 折叠）升序，缺失曲风排最后；字段相同保持排序前相对顺序，与曲库 `SortGenre` 规则一致。
- `--sort-by-field` 接受 `genre`，`--history[-json]` / `--top-played[-json]` 使用与 TUI 浮层相同的比较规则稳定排序。
- `--completion` 的 `--sort-by` 与 `--sort-by-field` 取值候选补上 `genre`，`--help` 文案同步。

## Capabilities

- `playback-history`：浮层排序循环新增曲风字段。
- `cli-launcher`：`--sort-by-field` 字段集与补全候选新增 `genre`。

## Impact

- 代码：`internal/tui/state.go`、`internal/tui/recent_top_sort.go`、`cmd/music-tui/cli_history.go`、`cmd/music-tui/cli_args.go`。
- 文档：`README.md` 命令行旗标表、`CHANGELOG.md`。
- 行为不变范围：排序撤销、过滤、时间窗口、导出、持久化均不变；历史或统计为空时仍为无操作。

## Non-Goals

- 不改变默认排序；不修改曲库排序、歌单/队列排序实现；不新增键位。

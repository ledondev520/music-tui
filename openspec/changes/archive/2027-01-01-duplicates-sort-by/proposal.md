# 重复曲目报告按成员数与质量排序

## Why

重复曲目报告浮层（`7`）与 CLI `--duplicate-report[-json]` 当前固定按艺术家/专辑/标题排序，无法快速看到成员最多（最需要清理）或最佳格式最差（最值得清理低质量副本）的组。最近播放与最常播放浮层已有 `o` 排序循环，重复报告缺少同样的排序能力；CLI 也只支持 `--query` 与 `--limit`。

## What Changes

- 重复曲目报告浮层（`7`）新增 `o`（`duplicates.sort`）在默认身份排序（Artist/Album/Title）→ 成员数降序（同数按身份）→ 最佳格式质量升序（低质量在前，同质量按身份）之间循环，标题显示当前排序标签，排序不改变底层 `dupGroups`；与 `u` 撤销无关（排序是瞬态视图，`Esc` 关闭恢复默认顺序）。
- CLI `--duplicate-report` / `--duplicate-report-json`（含 `--duplicate-report-m3u` / `--duplicate-report-m3u-all`）新增 `--sort-by identity|count|quality`（默认 `identity`，即现有行为）：`count` 按成员数降序，`quality` 按最佳格式质量升序，同值保持身份排序；`--completion` 与帮助文本列出候选值，并在 README 命令行表说明。

## Capabilities

- `playback-history`：重复曲目报告浮层排序。
- `keybinding-system`：新增 `duplicates.sort` 键位。
- `cli-launcher`：重复报告 `--sort-by` 取值与排序。

## Impact

- 代码：`internal/tui/duplicates.go`、`internal/tui/render_overlays.go`、`internal/tui/keymap.go`、`internal/tui/i18n.go`、`internal/tui/state.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_common.go`、`cmd/music-tui/cli_stats.go`、`cmd/music-tui/main.go`。
- 文档：`README.md`、`CHANGELOG.md`；`go generate ./...` 更新 README 键表与帮助 golden。

## Non-Goals

- 不改变重复分组判定与最佳格式选择；不新增持久化排序设置。

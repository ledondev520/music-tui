# Proposal: cli-history-commands

## Why

TUI 的最近播放（`5`）与最常播放（`6`）浮层以及 `--stats` 已可查看播放历史统计，但脚本无法直接读取最近播放列表或最常播放排行，也无法把它们导出为 M3U。CLI 已支持 `--search`/`--playlist-tracks` 等列表与 `--export-out` 导出，播放历史应复用同一套输出与导出语义。

## What Changes

- 新增 `--history`：按最新在前的顺序打印最近播放曲目，每行 `艺术家<TAB>标题<TAB>路径<TAB>播放时间`（时间为 RFC3339，未知时间输出 `-`；艺术家为空回退专辑艺术家，与 `--search` 一致），最后打印 `<N> history entries`，空历史只打印 `0 history entries` 并退出 0。
- 新增 `--top-played`：按播放次数从高到低打印最常播放曲目，每行 `艺术家<TAB>标题<TAB>路径<TAB>播放次数`，最后打印 `<N> tracks`，无统计时只打印 `0 tracks` 并退出 0。
- `--export-out <路径>` 可与 `--history` / `--top-played` 组合：不再打印列表而是写出对应曲目的扩展 M3U（与歌单导出格式一致），打印 `Exported N tracks to <路径>` 并退出 0。
- 参数校验：`--history` 与 `--top-played` 互斥，且与其他一次性模式（含 `--search` 等）冲突时作为参数错误退出非 0；`--export-out` 的合法组合扩展为 `--export-playlist`、`--search`、`--history`、`--top-played`。
- 规格：`cli-launcher` 新增「播放历史命令行」需求；README 与 `--help` 刷新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`：新 flag、冲突计数、`runHistory` / `runTopPlayed`（以及导出分支）、帮助文本；`cmd/music-tui/main_test.go` 新用例；README 功能表。

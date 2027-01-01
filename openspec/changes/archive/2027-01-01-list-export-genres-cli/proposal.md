# 命令行曲风分组列表与批量导出

## Why

曲库已支持按曲风排序与仅按专辑/艺术家列出分组，但命令行没有按曲风聚合的浏览与导出：用户无法快速查看曲库的曲风分布（每种曲风的艺术家数、曲目数、时长、最佳格式），也无法把每个曲风批量导出成独立 M3U/CSV 文件（按曲风整理到便携播放器是常见需求）。

## What Changes

- 新增 `--list-genres` / `--list-genres-json`：按曲风标签（清理控制字符、去首尾空白、大小写不敏感合并，空曲风曲目不计入）聚合曲库，文本每组 `曲风<TAB>艺术家数<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式`，摘要 `<N> genres`；JSON 数组字段 `genre`、`artists`、`tracks`、`duration_ms`、`best_format`（空曲库 `[]`）。默认按曲风名（大小写不敏感）升序。
- 新增 `--export-genres [--export-dir <目录>]`：为每种曲风写出 `<目录>/<曲风>.m3u`（`--csv` 写 `.csv`），已存在同名文件追加 `-2`、`-3` 后缀，打印 `Exported N genres to <目录>`。
- 四种模式支持 `--query`（匹配曲风名与成员艺术家名）、`--sort-by name|artists|tracks|duration`（后三者降序；列表默认 `name`）、`--limit`；导出模式还支持 `--absolute`、`--csv` 与 `--dry-run`（`Would export N genres to <目录>`）。`--export-dir` 同时适用于四个批量导出模式。

## Capabilities

- `cli-launcher`：新增曲风列表与批量导出命令行模式。

## Impact

- 代码：`cmd/music-tui/cli_library.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_common.go`、`cmd/music-tui/main.go`。
- 文档：`README.md`、`CHANGELOG.md`。
- 不受影响：TUI、已有专辑/艺术家列表与导出、曲库数据。

## Non-Goals

- 不新增 TUI 键位；不改变曲库 `SortGenre` 与收听统计的曲风排行；不为空曲风生成分组。

# 命令行导出专辑/艺术家分组为 M3U 文件

## Why

上一轮新增了 `--list-albums[-json]` 与 `--list-artists[-json]` 只读分组视图，TUI 分组视图也能 `w`/`W` 导出 M3U；但命令行用户仍无法把专辑组或艺术家组一次性导出成一批 M3U 文件（迁移到移动设备、备份到另一台机器的常见操作），只能手写循环拼 `--export-playlist`。成熟音乐管理器的 CLI 也提供按专辑/艺术家批量导出的能力。

## What Changes

- 新增 `--export-albums [--export-dir <目录>]`：按与 TUI 专辑视图相同的分组键把每个专辑写出为 `<目录>/<艺术家> - <专辑>.m3u`（默认数据目录 `exports/`），文件已存在时不覆盖（追加 `-2`、`-3` 后缀），打印 `Exported N albums to <目录>`；支持 `--query`（按分组字段过滤）、`--sort-by artist|album|tracks|duration`（只影响导出顺序）、`--limit <N>`、`--absolute`、`--csv`（写 `.csv`）与 `--dry-run`（`Would export N albums to <目录>`）。
- 新增 `--export-artists [--export-dir <目录>]`：按艺术家聚合，把每位艺术家的全部曲目（按曲库默认顺序）写出为 `<目录>/<艺术家>.m3u`；其余修饰旗标同上（`--sort-by name|albums|tracks|duration`，打印 `Exported N artists to <目录>`）。
- `--export-dir <目录>` 现在也可配合这两个新导出模式（原先仅允许 `--export-all-playlists`）。

## Capabilities

- `cli-launcher`：新增两个批量导出命令行模式及 `--export-dir` 适用范围。

## Impact

- 代码：`cmd/music-tui/cli_library.go`（复用专辑/艺术家聚合与排序函数）、`cmd/music-tui/cli_args.go`、`cmd/music-tui/main.go`。
- 文档：`README.md`、`CHANGELOG.md`。
- 不受影响：已有 `--export-all-playlists` 行为、列表模式（`--list-albums` / `--list-artists`）、TUI 导出、曲库数据。

## Non-Goals

- 不改变 M3U 扩展头格式与 CSV 列结构；不新增 TUI 键位；不覆盖已有导出文件。

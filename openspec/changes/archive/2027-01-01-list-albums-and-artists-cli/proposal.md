# 命令行 --list-albums 与 --list-artists 浏览分组

## Why

TUI 的分组视图可按专辑 / 艺术家浏览曲库（曲目数、总时长、最佳格式），但命令行用户只能列出曲目或歌单，无法按专辑或艺术家汇总浏览，无法在脚本里核对专辑完整性、找出曲目数异常的专辑或艺术家清单。成熟音乐管理器的命令行也常提供这类层级列表。

## What Changes

- 新增 `--list-albums` / `--list-albums-json`：按与 TUI 专辑分组相同的分组键（专辑艺术家 → 专辑，大小写不敏感）聚合曲库，输出每组艺术家、专辑、曲目数、总时长（毫秒）与最佳格式。
- 新增 `--list-artists` / `--list-artists-json`：按曲目艺术家（回退专辑艺术家）聚合，输出艺术家、专辑数、曲目数、总时长（毫秒）。
- 两者遵循现有列表修饰旗标：`--query <查询>` 按分组字段（共享子串分词语义）过滤分组、`--sort-by <字段>` 排序（`--list-albums`: `artist`、`album`、`tracks`、`duration`；`--list-artists`: `name`、`albums`、`tracks`、`duration`）、`--limit <N>` 截断；分组顺序默认与 TUI 专辑视图一致（专辑默认排序；艺术家按艺术家名），输出摘要行 `<N> albums` / `<N> artists`。

## Capabilities

- `cli-launcher`：新增两个列表命令行模式及其 JSON 变体。

## Impact

- 代码：`cmd/music-tui/cli_library.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/main.go`、`cmd/music-tui/cli_common.go`。
- 文档：`README.md`、`CHANGELOG.md`。
- 不受影响：TUI 分组视图与导出、已有列表/导出模式、曲库数据。

## Non-Goals

- 不新增 TUI 键位；不改变 TUI 分组视图与曲库排序；不提供写操作。

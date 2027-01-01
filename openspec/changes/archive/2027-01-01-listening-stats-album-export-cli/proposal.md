# CLI 常听专辑曲目导出

## Why

收听统计有 `--listening-stats-export <路径>`（常听曲目）与 `--listening-stats-export-artists <路径>`（常听艺术家群组曲目），TUI 收听统计浮层也有 `w` / `W` 两个导出。但常听专辑排行（`Top albums`）没有对应的 CLI 导出，用户在命令行无法按与 TUI 一致的专辑排行口径导出常听专辑曲目。

## What Changes

- 新增 `--listening-stats-export-albums <路径>`：与 `--listening-stats` 或 `--listening-stats-json` 同用，按常听专辑排行（专辑的清理后专辑名与艺术家组合，大小写不敏感）的顺序写出这些专辑的已播放曲目（同一专辑内按播放次数降序、标题升序、ID 升序），支持 `--query`、`--listening-stats-days`、`--absolute`、`--csv` 与 `--dry-run`。
- 与 `--listening-stats-export` / `--listening-stats-export-artists` 互斥；单独使用、空路径或与 `--listening-stats[-json]` 以外模式同用退出 2。

## Capabilities

- `cli-launcher`：收听统计常听专辑导出选项解析与输出。

## Impact

- 代码：`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_stats.go`、`cmd/music-tui/main.go`、`internal/store/listening_stats.go`。
- 文档：`README.md` 命令行表、`CHANGELOG.md`。
- 不受影响：聚合算法、现有导出模式、TUI。

## Non-Goals

- 不改变 `--listening-stats` 文本或 JSON 输出；不新增 TUI 键位。

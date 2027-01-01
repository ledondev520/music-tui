# 收听统计常听曲风完整化与导出

## Why

收听统计浮层的 `Top genres` 区块目前只读且只显示前 5 个曲风，也没有导出常听曲风曲目的入口；同时收听统计浮层里的收藏标记已覆盖曲目、艺术家与专辑行，但曲风行仍不显示。`--listening-stats-export*` 已有曲目/艺术家/专辑三个导出，缺常听曲风导出的 CLI 对应。

## What Changes

- 收听统计浮层 `Top genres` 行升级为与艺术家/专辑行同级的可选中组行（线性光标覆盖 Top tracks、Top artists、Top albums、Top genres），显示与艺术家/专辑相同口径的收藏标记（该曲风已加载曲目中任一收藏即实心，曲风行不再只读）；`Enter` 播放该曲风全部已加载曲目、`e`/`E` 整组入队（5 秒 `u` 撤销）、`w` 导出为 M3U、`a` 加入歌单、`i` 查看首曲信息、`L` 整组收藏切换。
- 新增 CLI `--listening-stats-export-genres <路径>`（与 `--listening-stats` 或 `--listening-stats-json` 同用）：按常听曲风排行顺序导出各曲风的已播放曲目（同一曲风内播放次数降序、标题升序、ID 升序），支持 `--query`、`--listening-stats-days`、`--absolute`、`--csv` 与 `--dry-run`，与另三个导出互斥。
- 新增 `store.ListeningStatsGenreTracks` 与 `store.ListeningStatsGenreLabel`（导出既有 `listeningStatsGenreLabel`），分组口径与 `TopGenres` 一致。

## Capabilities

- `playback-history`：收听统计浮层可选中曲风行与操作。
- `library-browsing`：浮层收藏标记覆盖曲风行。
- `cli-launcher`：`--listening-stats-export-genres`。

## Impact

- 代码：`internal/store/listening_stats.go`、`internal/tui/listening_stats.go`、`internal/tui/render_listening_stats.go`、`internal/tui/keys.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_stats.go`、`cmd/music-tui/main.go`。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals

- 不改动聚合排行算法与 Top 5 上限；不新增 TUI 键位。

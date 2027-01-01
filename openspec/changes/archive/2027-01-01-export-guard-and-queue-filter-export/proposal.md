# 批量导出跳过未变化文件与队列浮层过滤导出

## Why

批量导出（`--export-all-playlists`、`--export-albums`、`--export-artists`、`--export-genres` 与 TUI 分组 `W`）每次都会生成带 `-2`、`-3` 后缀的新文件，即使内容与已有文件完全相同，反复导出会堆积重复副本；同时队列浮层 `w` 导出的是完整队列，过滤生效时用户无法只导出可见的队列子集（其他浮层 `w` 都导出当前显示列表）。

## What Changes

- 所有批量导出（CLI 四个 `--export-*` 与 TUI 分组 `W`）在唯一命名前先检查同名目标：若已存在且内容与待写内容字节相同，直接复用该文件不写新副本；内容不同才追加 `-2`、`-3` 后缀。
- 队列浮层 `w` 在过滤生效时只导出当前过滤出的队列条目（保持队列顺序、跳过曲库缺失项），无过滤时行为不变；导出文件名仍为 `Queue.m3u`，标题与状态提示不变。
- `--dry-run` 统计保持按分组数 N，不因去重跳过文件而改变输出格式。

## Capabilities

- `cli-launcher`：批量导出去重。
- `keybinding-system` / `playback-queue`：队列浮层 `w` 导出遵守过滤。

## Impact

- 代码：`cmd/music-tui/cli_library.go`（`writeGroupExportDir`、`runExportAllPlaylists`）、`internal/tui/actions_playlist.go`（`cmdExportGroups`）、`internal/tui/queue.go`（`actionQueueExport`）。
- 文档：`README.md`、`CHANGELOG.md`。
- 不受影响：单文件导出（`--export-playlist` 等）覆盖规则不变；TUI `cmdExportTracks` 单文件行为不变；已有导出文件不被删除。

## Non-Goals

- 不自动删除旧的 `-2`、`-3` 副本；不改变 M3U/CSV 内容格式；不改动词曲目本身的顺序。

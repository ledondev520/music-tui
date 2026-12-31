# M3U 导出的 --dry-run 预览

## Why
`--clear-*`、`--sort-*`、歌单增删等写模式都支持 `--dry-run` 只打印 `Would ...` 预览；但会写出文件的 M3U 导出模式（`--export-playlist`、`--search --export-out`、`--list-tracks --export-out`、`--history --export-out`、`--top-played --export-out`、`--export-queue`、`--export-all-playlists`）尚未支持，脚本无法在不创建文件的前提下预检导出条数与目标路径。

## What Changes
- 上述导出一致支持 `--dry-run`：不写入或覆盖任何文件，只打印 `Would export N tracks to <路径>`（`--export-all-playlists` 打印 `Would export N playlists to <目录>`，N 为将导出的歌单数）并退出 0；路径解析、过滤、排序与 `--limit` 截断等校验与真实导出一致（歌单不存在等运行期错误仍以 1 退出）。
- `--dry-run` 允许集合加入导出模式；帮助、README、CHANGELOG 与测试同步。

## Capabilities
- `cli-launcher`：扩展 `--dry-run` 对 M3U 导出模式的支持。

## Impact
- 代码：`cmd/music-tui/cli_args.go`、`cli_playlist.go`、`cli_queue.go`、`cli_library.go`、`cli_history.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变真实导出的文件内容与摘要文案；`--export-playlist` 等仍不在 `--dry-run` 时写文件。

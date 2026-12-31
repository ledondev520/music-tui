# Proposal: cli-import-all-playlists

## Why

第 394 轮新增了 `--export-all-playlists`（把全部歌单导出为目录下的 M3U 文件），但反向恢复缺少对应命令：只能 `--import-playlist <单个文件>` 逐个导入。备份目录还原或迁移机器时需要批量导入目录中全部 `.m3u` 文件。新增 `--import-all-playlists <目录>` 复用 `ParseM3U` 与 `Store.ImportPlaylist` 语义（文件名作歌单名、重名追加数字后缀、未匹配路径静默跳过）。

## What Changes

- 新增 `--import-all-playlists <目录>`：按文件名字典序扫描该目录下所有 `.m3u` 文件（不递归），逐个解析并以 `library.M3UImportName(path)` 作为歌单名导入（重名自动数字后缀），向标准输出打印 `Imported N playlists (M tracks)` 并退出 0。目录中无 `.m3u` 文件时打印 `Imported 0 playlists (0 tracks)` 并退出 0。
- 目录不存在或不是目录、任一 M3U 解析失败时输出可读错误并退出 1（已导入的歌单保留，不要求回滚）；与其它一次性模式同时提供时作为参数错误退出 2。帮助文本与 README 刷新。
- 规格：`cli-launcher` 新增「歌单批量导入命令行」需求。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`：新 flag、校验、`runImportAllPlaylists`；`cmd/music-tui/main_test.go` 新用例；README 功能表。

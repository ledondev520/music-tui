# Proposal: cli-playlist-manage

## Why

命令行已能列出、导出、导入歌单（`--list-playlists`、`--export-playlist`、`--import-playlist`），但重命名与删除只能进 TUI 手动操作。脚本化歌单管理（批量导入后改名、清理临时歌单）需要对应的命令行入口，与现有一次性模式保持一致的行为、退出码与输出格式。

## What Changes

- 新增 `--rename-playlist <名称>` 与 `--rename-to <新名称>`：按名称查找歌单（接受 `favorites`/本地化收藏名但拒绝重命名内置收藏歌单），重命名为新名称后向标准输出打印 `Renamed <旧名> to <新名>` 并退出 0；名称不存在、目标名称为空或与已有歌单重名、或目标是收藏歌单时向标准错误输出可读错误并退出非 0。
- 新增 `--delete-playlist <名称>`：按名称查找并删除歌单（含其曲目关联），打印 `Deleted playlist <名称>` 并退出 0；不存在或对内置收藏歌单操作时报错退出非 0。
- 与其它一次性模式互斥：`--rename-playlist`、`--rename-to`、`--delete-playlist` 任意组合或与 export/import/list/queue/search/stats/export-queue 同时提供都作为参数错误退出 2；帮助文本列出新选项；均不启动 TUI、不初始化音频。
- 规格：`cli-launcher` 新增「歌单重命名命令行」「歌单删除命令行」两个需求；README 功能表更新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`（flag、help、`runRenamePlaylist`、`runDeletePlaylist`）、`cmd/music-tui/main_test.go`、`README.md`。

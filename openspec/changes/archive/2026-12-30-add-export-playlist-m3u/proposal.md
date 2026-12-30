# Proposal: add-export-playlist-m3u

## Why

歌单在应用内可见但无法带出到其他播放器或备份，用户也无法把歌单变成文件交给脚本。成熟音乐管理器（MusicBee、foobar2000、Strawberry、cmus）都支持把歌单导出为 M3U。本轮为歌单列表增加 `E`（`playlist.export_m3u`）把选中歌单导出为 M3U 文件，并提供 `--export-playlist` 命令行入口，在启动 TUI 之前一次性导出并退出，便于脚本化。

## What Changes

- 存储/库：`library.WriteM3U(path string, tracks []library.Track) error`（`#EXTM3U` 头、每首 `#EXTINF:<秒>,<显示标题>` + 文件路径；路径含换行时替换为空格，UTF-8 写出，覆盖目标文件，临时文件写入后 rename 保证原子性）。新增 `store.GetPlaylistByName(name)` 便于命令行按名称查找歌单。
- TUI：歌单列表层绑定 `E`（`playlist.export_m3u`），导出光标选中的歌单（含过滤态下的真实歌单）到 `<data dir>/exports/<歌单名>.m3u`（文件名中的路径分隔符与控制字符替换为 `_`，重名自动覆盖）；状态栏显示本地化成功路径提示（`Exported to %s` / `已导出到 %s`）；空歌单也允许导出（仅 `#EXTM3U` 头）；导出失败显示本地化错误。
- CLI：新增 `-export-playlist <name>` / `--export-playlist <name>` 与 `-export-out <path>` / `--export-out <path>`（默认 `<data dir>/exports/<name>.m3u`）：在打开数据库后按名称（或内置 `favorites` 名）查找歌单、写出 M3U 到输出路径、打印 `Exported <n> tracks to <path>` 后退出 0；歌单不存在或写出失败时向 stderr 输出可读错误并退出 1；该模式 SHALL NOT 启动 TUI、初始化音频或修改会话状态。
- 帮助输出列出新选项；README 功能表与键位表更新；规格：`playlist-management` 新增「歌单导出 M3U」；`cli-launcher` 新增「歌单导出命令行」；`keybinding-system` 新增「歌单列表导出键位」。

### Non-Goals

- 不导入 M3U；不导出相对路径或扩展 M3U（EXTINF 之外的元数据）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: M3U 导出与安全文件名。
- `cli-launcher`: 导出模式参数与退出码。
- `keybinding-system`: 歌单列表 `E` 绑定。

## Impact

- `internal/library/m3u.go` / `m3u_test.go`；`internal/store/playlist.go`: `GetPlaylistByName`；`internal/tui/actions_playlist.go`: `cmdExportPlaylist`、`exportPlaylistPath`；`internal/tui/keys_playlist.go`；`internal/tui/keymap.go` / `i18n.go`；`cmd/music-tui/main.go` 参数与导出执行；`README.md`、golden、`CHANGELOG.md`。
- 测试：`internal/library/m3u_test.go`、`internal/tui/playlist_export_test.go`、`cmd/music-tui/main_test.go`。

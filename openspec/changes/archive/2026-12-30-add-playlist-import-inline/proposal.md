# Proposal: add-playlist-import-inline

## Why

上一轮加入了歌单导出 M3U，但导出的歌单无法回到应用内；同时用户手头已有其他播放器的 M3U 歌单也无法导入。成熟音乐管理器（MusicBee、foobar2000、cmus）都支持 M3U 导入。本轮补齐导入：库层解析 M3U，TUI 歌单列表新增 `b`（`playlist.import_m3u`）从数据目录 `exports/` 或用户指定路径导入？为保持简单与可脚本化，TUI 用内联输入框（复用歌单新建输入流程）输入 M3U 文件路径创建新歌单，同时提供 `--import-playlist <path>` 命令行入口。

## What Changes

- 库层：`library.ParseM3U(path string) ([]string, error)` 解析 M3U/M3U8：忽略空行与以 `#` 开头的行（`#EXTINF` 等），每行取曲目路径（支持相对路径按 M3U 文件所在目录解析为绝对路径；支持 Windows 盘符与 URL 原样返回），返回去重后的路径列表（保持首次出现顺序）。`library.ParseM3UReader(r io.Reader)` 供测试与内存解析。
- 存储：`Store.ImportPlaylist(name string, paths []string) (Playlist, int, error)`：按路径大小写不敏感? 与曲库 `tracks.path` 精确匹配（已存路径为同步时写入的原始路径），把命中的曲目按 M3U 顺序追加到新歌单（忽略未命中路径并返回命中数）；新歌单名称重名时复用 `(copy)` 式后缀? 用 `uniquePlaylistName` 生成不重名名称（与 DuplicatePlaylist 共享逻辑）。未知歌单/空名报错。
- TUI：新增 `playlistInputImport` 输入模式（歌单列表内联输入，复用 `nameInput` 与 `scopeInputName` footer，提示文案 `playlist_import_prompt`"M3U file path"）；提交后调用 `cmdImportPlaylist(name, path)`：解析失败或文件不存在显示本地化错误并保持输入框？关闭输入并显示 `playlist_import_error: <err>`；成功则创建歌单、聚焦新歌单、显示 `Imported %d tracks into %s`（含未命中忽略）。
- 键位：歌单列表层 `b`（`playlist.import_m3u`），帮助/README 重新生成。
- CLI：`--import-playlist <m3u path> [--import-name <name>]`：打开数据库后解析并导入（名称默认 M3U 文件基名去扩展名），打印 `Imported N tracks into <name>` 后退出 0；文件不存在/无有效曲目/名称缺失报错退出非 0；不启动 TUI。
- 规格：`playlist-management` 新增「M3U 导入」；`cli-launcher` 新增「歌单导入命令行」；`keybinding-system` 新增「歌单列表导入键位」。

### Non-Goals

- 不解析 `#EXTINF` 元数据（仅用路径）；不做目录递归导入；不覆盖同名歌单（自动后缀）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: M3U 解析与导入歌单。
- `cli-launcher`: 导入命令行参数与退出码。
- `keybinding-system`: 歌单列表 `b` 绑定。

## Impact

- `internal/library/m3u.go`: `ParseM3U` / `ParseM3UReader`；`internal/store/playlist.go`: `ImportPlaylist`、共享唯一命名；`internal/tui/model.go` / `keys_playlist.go` / `actions_playlist.go` / `keymap.go` / `i18n.go` / `render_tab_playlist.go`（导入输入提示）；`cmd/music-tui/main.go`。
- 测试：`internal/library/m3u_test.go`、`internal/store/playlist_test.go`、`internal/tui/playlist_import_test.go`、`cmd/music-tui/main_test.go`；README、golden、CHANGELOG。

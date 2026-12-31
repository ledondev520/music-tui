# 歌单列表按字段排序（o）与撤销

## Why
歌单列表层已有 `J`/`K` 逐位移动与 `V` 反转，但无法按名称 / 曲目数 / 时长 / 创建时间一键重排歌单列表并持久化；命令行已有 `--list-playlists --sort-by`，TUI 侧缺少对称操作。成熟播放器（foobar2000、MusicBee 播放列表管理器）支持按名称或曲目数排序列表。

## What Changes
- TUI 歌单列表层（歌单列表层作用域）新增 `playlist.list_sort` 绑定到 `o`：按 `name`（不区分大小写升序）→ `tracks`（曲目数降序）→ `duration`（总时长降序）→ `added`（创建时间升序，零时间最后）循环重排收藏之外的歌单并持久化，内置 Favorites 固定在首位；光标跟随排序前选中的歌单；显示本地化 `Sort: <字段>` 提示；非收藏歌单不超过 1 个时为静默 no-op。
- 纳入 5 秒撤销窗口（`playlist.undo_delete`），撤销恢复排序前的完整顺序并定位到排序前选中的歌单。
- 帮助浮层、README 生成键位表、golden fixtures 与 CHANGELOG 同步。

## Capabilities
- `keybinding-system`：新增歌单列表排序键位要求。
- `playlist-management`：新增歌单列表排序与撤销要求。

## Impact
- 代码：`internal/tui/keymap.go`、`keys_playlist.go`、`state.go`、`i18n.go`、测试、golden fixtures。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `J`/`K`/`V` 与 `--list-playlists --sort-by` 行为；不改 CLI。

# 歌单列表反转（V）与撤销

## Why
歌单曲目层、队列浮层与 CLI 都已支持反转；歌单列表层已有 `J`/`K` 逐位移动与撤销，但缺少一键反转收藏之外歌单顺序的操作。用户排序多个歌单后想快速倒序时只能反复按 `J`/`K`。

## What Changes
- TUI 歌单列表层（`playlist.list`）新增 `playlist.list_reverse` 绑定到 `V`：把收藏之外的全部歌单顺序反转并持久化（内置 Favorites 固定在首位），保持光标跟随原选中的歌单（若选中的是 Favorites 则定位首项），显示本地化状态提示（含反转的歌单数）；收藏之外不超过 1 个歌单时为静默 no-op。
- 纳入 5 秒撤销窗口（`playlist.undo_delete` `u`），恢复反转前的完整顺序并定位到反转前选中的歌单。
- 帮助浮层、README 生成键位表、golden fixtures 与 CHANGELOG 同步。

## Capabilities
- `keybinding-system`：新增歌单列表反转键位要求。
- `playlist-management`：新增歌单列表反转与撤销要求。

## Impact
- 代码：`internal/tui/keymap.go`、`keys_playlist.go`、`state.go`、`i18n.go` 与测试、golden fixtures。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `J`/`K` 单步移动与删除撤销语义；不改 CLI。

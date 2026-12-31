# TUI 队列与歌单反转顺序（V）

## Why
TUI 的队列浮层与歌单曲目层级已有随机重排（`S`）、排序（`o`）、去重（`D`），但缺少「反转当前顺序」这一常见整理动作；命令行已有 `--queue-reverse`，而 TUI 与 CLI 之间缺少对称能力，且歌单根本没有反转入口。成熟播放器（mpd/ncmpcpp 队列反转、MusicBee 歌单反转）都把反转作为重排操作的一等公民。

## What Changes
- 队列浮层作用域（`overlay.queue`）新增 `queue.reverse` 绑定到 `V`：反转整个持久化队列顺序（含缺失条目），清空队列筛选、光标回到首项、显示本地化状态提示，并纳入 5 秒 `u` 撤销窗口（`queue.undo_clear`）。长度 ≤1 时为静默 no-op。
- 歌单曲目作用域（`playlist.tracks`）新增 `playlist.reverse` 绑定到 `V`：反转当前歌单曲目顺序并写回、清空筛选、显示本地化提示，支持 5 秒 `u` 撤销（`playlist.undo`）；≤1 首时 no-op。
- 帮助浮层、README 生成键位表与 golden fixture 同步更新。

## Capabilities
- `keybinding-system`：新增 `queue.reverse` / `playlist.reverse` 绑定要求。
- `playback-queue`：新增队列反转行为要求。
- `playlist-management`：新增歌单反转行为要求。

## Impact
- 代码：`internal/tui/keymap.go`、`queue.go`、`context_playlist.go`、`state.go`、`i18n.go` 与测试、golden fixtures。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不新增 CLI 旗标（`--queue-reverse` 已存在），不改变既有 `S`/`o`/`D`/`J`/`K` 语义。

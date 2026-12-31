# 队列浮层移除缺失曲目（X）

## Why
TUI 队列浮层在曲库重扫、文件被删除后仍保留已不在曲库的队列 ID（渲染为缺失标记、播放时跳过），但目前只能逐条 `x` 删除或用 `C` 清空；命令行已有 `--queue-prune` 一键移除缺失 ID。队列浮层缺少对称入口，且 `u` 撤销应能恢复被移除的缺失条目。成熟播放器（mpd/mopidy 队列清理、Clementine 移除缺失文件）都提供一键清理缺失条目的命令。

## What Changes
- 队列浮层作用域（`overlay.queue`）新增 `queue.prune` 绑定到 `X`：移除队列中所有不在曲库的条目，保留仍在曲库条目的相对顺序，清空队列筛选、光标夹紧到有效范围，显示本地化状态提示（含移除数量）；无可移除项时为静默 no-op。纳入 5 秒 `u` 撤销窗口（`queue.undo_clear`），恢复完整队列与光标。
- 帮助浮层、README 生成键位表与 golden fixture 同步更新。

## Capabilities
- `keybinding-system`：新增 `queue.prune` 绑定要求。
- `playback-queue`：新增队列移除缺失条目行为要求。

## Impact
- 代码：`internal/tui/keymap.go`、`queue.go`、`state.go`、`i18n.go` 与测试、golden fixtures。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 CLI `--queue-prune` 的行为，不新增 CLI 旗标。

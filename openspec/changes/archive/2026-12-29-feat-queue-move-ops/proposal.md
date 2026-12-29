## Why

播放队列浮层目前只能移除与清空，无法临时调整顺序；成熟播放器（如 cmus 队列、ncmpcpp 队列视图）允许在队列内上下移动待播曲目，让“下一首”既能插队也能微调先后。与歌单的 `J`/`K` 移动体验保持一致可降低学习成本。

## What Changes

- 新增动作 `queue.move_down` / `queue.move_up`，在队列浮层作用域绑定 `J` / `K`，将选中队列项向下/向上移动一位（首项上移、末项下移为无操作，光标随选中项移动并保持可见）。
- 当队列中有多个项时，队列浮层 footer 增加 `J/K 移动` 提示；仅有一项或空队列时不显示。
- 状态栏 / 帮助 / README 由键位注册表自动派生新键位。

## Capabilities

- 修改 `playback-queue`：队列面板支持移动选中项。
- 修改 `keybinding-system`：最终键位映射与队列浮层 footer 提示。

## Impact

- 代码：`internal/tui/keymap.go`、`internal/tui/i18n.go`、`internal/tui/queue.go`、`internal/tui/keymap_display.go`
- 文档：`README.md` 由 `go generate ./...` 重新生成

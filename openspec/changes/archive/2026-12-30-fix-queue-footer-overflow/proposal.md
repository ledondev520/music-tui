## Why

键位规格要求浮层 footer 显示 2-4 个 chip 且 `Esc` 永远最后。上一轮为队列浮层加入 `J/K` 移动与 `Enter` 播放后，含 2 项及以上队列的 footer 变成了 5 个 chip（`Enter Play`、`J/K Move`、`x Remove`、`C Clear all`、`Esc Close`），超出 2-4 个的约束并挤压浮层宽度。

## What Changes

- 收紧队列浮层 footer 槽位为最多 4 个 chip：`Enter Play`、`J/K Move`、`x Remove`、`Esc Close`（`C Clear all` 仍绑定在帮助与 README 中，但不再占用 footer 槽位）。空队列仅 `Esc Close`；单项队列去掉 `J/K Move` 保持 4 个以内。
- 更新 `keybinding-system` 规格的四层键位提示以反映队列浮层 footer 的槽位组成，并补充 queue.golden。

## Capabilities

- 修改 `keybinding-system`：浮层 footer 2-4 chip 约束下的队列浮层槽位。

## Impact

- 代码：`internal/tui/keymap_display.go`、`internal/tui/testdata/golden/queue.golden`
- 文档：`README.md` 不变（`C` 仍在全局键位表中，由注册表生成）

## Why

状态栏截断过长状态消息时使用 `truncate(msgText, maxMsgW-1) + "…"`：`truncate` 自身已经以 `…` 结尾（`ansi.Truncate(s, maxW, "…")`），再追加一个 `…` 会显示双重省略号（如 `very long stateme……`），且实际可用宽度少一列。

## What Changes

- 状态栏状态消息截断改为单次 `truncate(msgText, maxMsgW)`，不再重复追加省略号。
- 新增测试：长状态消息在宽度不足以显示完整消息时以单个省略号结尾且可见宽度不超过终端宽度。
- 更新 `keybinding-system` 规格，补充截断只追加一次省略号的场景。

## Capabilities

- `keybinding-system`：状态栏过长状态消息截断为单省略号且不超出终端宽度。

## Impact

- 文件：`internal/tui/render_statusbar.go`、`internal/tui/keymap_audit_test.go`（或新测试）。
- 不受影响：状态消息未超宽时的显示、pinned chip 预留宽度与状态栏总宽度约束。

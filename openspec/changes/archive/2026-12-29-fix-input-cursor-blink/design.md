## Context

`textinput.Focus()` 返回 `cursor.BlinkCmd()`，到期后发出 `cursor.BlinkMsg`，模型需再次 `Update(msg)` 以翻转光标可见性并排出下一次 blink。`Update` 只在末尾把消息转发给 `overlaySearch` 的搜索框，其他输入框的 blink 消息落入 default 分支被丢弃，导致光标停留在第一次 blink 后的状态且不再续期。

## Decisions

- 在 `Update` 的类型 switch 中显式处理 `cursor.BlinkMsg`，复用与 `forwardToInput` 相同的输入态到输入框映射（新增 `blinkActiveInput` 辅助函数）。
- 不修改 `forwardToInput`（仅接收 `tea.KeyMsg`），避免把非按键消息误当按键处理。
- 未聚焦/无输入态时忽略消息，返回 nil。

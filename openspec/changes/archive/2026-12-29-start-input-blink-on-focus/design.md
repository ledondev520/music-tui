## Context

Bubbles `textinput.Model.Focus()` 返回 `cursor.BlinkCmd()`（等待一个 BlinkSpeed 后产生 `cursor.BlinkMsg`）。此前搜索动作丢弃该命令（返回 nil），设置编辑返回 nil；其他输入入口额外返回 `textinput.Blink`（`initialBlinkMsg`），在 `cursor.Update` 里会再次触发 `BlinkCmd`，与 `Focus` 已经启动的定时器重复。

## Decisions

- 统一使用 `Focus()` 的返回值作为命令；`Update` 已新增 `cursor.BlinkMsg` 分派（前一变更），闪烁链可继续续期。
- 删除多余的 `textinput.Blink` 返回值与未使用的 import。

## Why

设置面板提交文本字段时会对输入做 `TrimSpace` 再保存（p2chip 选项总是保存裁剪后的值，音乐目录校验与比较也使用裁剪后的值），但提交后输入框保留用户输入的原值（可能带前后空白）。返回浏览态后界面渲染的是输入框的值，导致浏览态显示与已生效/已持久化的配置不一致；例如输入 `"  --sf2 nes  "` 提交后实际保存 `"--sf2 nes"`，面板却继续显示带空格的文本，再次进入编辑态也带着这些空格。

## What Changes

- 文本字段确认提交后把输入框规范化为当前生效值：p2chip 选项提交后输入框设为裁剪后的生效选项；音乐目录提交（无论是否改变、是否与当前目录相同）后输入框设为当前生效目录。

## Capabilities

- `settings-session`（修改）

## Impact

- 仅影响 `internal/tui/keys_settings.go` 的 `settingsCommitField` 与 `settings-session` 规格。

## Non-Goals

- 不改变目录校验规则与无效路径提示。
- 不改变编辑态重扫的既有行为。

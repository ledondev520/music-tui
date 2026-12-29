## Why

设置面板的文本字段（音乐目录、p2chip 选项）在编辑态按 Esc 取消时，只退出编辑状态而不恢复输入框内容。`renderSettingsOverlay` 在非编辑态显示 `musicDirInput.Value()` / `settingsInput.Value()`，因此取消后浏览态仍显示被放弃的输入（例如一个不存在的目录路径），与当前生效的 `musicDir` / `chip8Options` 不一致；再次进入编辑态也会从被放弃的内容继续。提交时校验失败（目录不存在）同样退出编辑态但保留非法路径显示。

## What Changes

- 取消音乐目录 / p2chip 选项编辑动作时，把输入框恢复为当前生效值（`a.musicDir` / `a.chip8Options`）。
- 音乐目录提交因路径无效被拒绝时，同样把输入框恢复为当前生效的 `a.musicDir`。
- 新增测试：取消编辑后输入框与生效值一致；无效目录提交后输入框恢复且不持久化；有效提交仍写入新值。
- 更新 `settings-session` 规格，补充取消与校验失败后输入框恢复的场景。

## Capabilities

- `settings-session`：设置文本字段取消编辑或校验失败后显示与生效值保持一致。

## Impact

- 文件：`internal/tui/keys_settings.go`、测试文件。
- 不受影响：有效提交、编辑态输入、Ctrl+R 重扫保存逻辑与设置面板布局。

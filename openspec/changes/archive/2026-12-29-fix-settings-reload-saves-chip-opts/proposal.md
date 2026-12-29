## Why

`settings-session` 规格规定「全局重新扫描在设置编辑态 SHALL 先保存当前字段再触发同步」。但 `settingsReloadLibrary` 只读取并校验 `musicDirInput`，当用户正在编辑 p2chip 选项（`settingsActive == settingsFieldChipOpts`、`settingsEditing == true`）时按 `Ctrl+R`，输入框中的新选项被直接丢弃且不持久化，与规格不符；同时旧选项对应的转换缓存也没有失效。

## What Changes

- `settingsReloadLibrary` 根据 `settingsActive` 在重扫前保存当前文本字段：正在编辑 p2chip 选项时与 `settingsCommitField` 走同一保存逻辑（更新 `chip8Options`、持久化并在值变化时清空 chip 缓存）；正在编辑音乐目录时沿用现有校验与持久化。
- 抽出共享的 `saveChipOptions(opts string)` 辅助，`settingsCommitField` 与 `settingsReloadLibrary` 复用。
- 新增测试：编辑 p2chip 选项态按 `Ctrl+R` 保存新值并触发扫描；编辑目录态行为保持不变。
- 更新 `settings-session` 规格场景补充 p2chip 字段。

## Capabilities

- `settings-session`：设置编辑态重扫保存当前字段（目录或 p2chip 选项）。

## Impact

- 文件：`internal/tui/keys.go`、`internal/tui/keys_settings.go`、`internal/tui/keys_handlers_test.go`、`openspec/specs/settings-session/spec.md`（通过 delta）。
- 不受影响：浏览态 `Ctrl+R`、`Enter` 提交与取消语义、目录校验。

## Context

`handleSettingsAction` 的 `scopeOverlaySettingsEdit` 分支在 `actionSettingsCancel` 只把 `settingsEditing=false` 并 Blur，不改输入框；渲染浏览态直接读取输入框值。`settingsCommitField` 校验新目录失败时同样只返回提示。

## Decisions

- 在取消分支与 `settingsCommitField` 的目录校验失败分支把 `musicDirInput` 重置为 `a.musicDir`、`settingsInput` 重置为 `a.chip8Options`（按当前 `settingsActive` 或两者统一重置均可；统一重置更简单且不改变另一字段的逻辑值——另一字段本来也可能已被取消修改）。
- 统一在取消时恢复两个输入框为各自当前生效值；提交失败时恢复目录输入框。

## Risks / Trade-offs

- 测试中直接设置 `musicDirInput.SetValue(dir)` 而在进入编辑前—现有测试先 `openSettings` 或手动设置；按需保持兼容：现有 `TestSettingsCommitAndCancelTextFields` 取消后未检查输入框值，不会失败。

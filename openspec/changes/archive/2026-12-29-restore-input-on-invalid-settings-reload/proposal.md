## Why

`settingsReloadLibrary` 在音乐目录输入无效（不存在或不是目录）时只显示 `dir_not_found` 提示并返回，但此前已把 `settingsEditing` 置 false、Blur 输入框。浏览态渲染直接读取输入框值，因此设置面板继续显示被拒绝的目录路径，而不是当前生效的 `musicDir`，与提交路径（已在相邻修复中恢复输入框）不一致。

## What Changes

- `settingsReloadLibrary` 目录校验失败分支把 `musicDirInput` 恢复为当前生效的 `a.musicDir`，`settingsInput` 恢复为当前 `a.chip8Options`（若本次已保存 p2chip 选项则为其新值）。
- 新增测试：设置编辑态输入无效目录后触发 `global.reload`，输入框恢复为当前生效目录且不持久化；p2chip 选项已保存时输入框保持新值。
- 更新 `settings-session` 规格的「编辑态重扫」/「取消编辑」说明，补充无效目录重扫路径的恢复场景。

## Capabilities

- `settings-session`：设置面板在无效目录重扫被拒绝后输入框显示保持与生效配置一致。

## Impact

- 文件：`internal/tui/keys.go`、测试文件。
- 不受影响：有效目录重扫、p2chip 选项重扫保存与设置面板其余行为。

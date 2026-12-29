## Why

设置编辑态触发 `global.reload` 成功保存并切换音乐目录后，输入框保留用户原始输入（可能带前后空白），浏览态渲染输入框内容，导致浏览态显示的目录与生效目录不一致；p2chip 选项在目录校验失败分支虽然恢复了，但成功重扫路径同样未把选项输入框规范化为裁剪后的生效值。

## What Changes

- `settingsReloadLibrary` 在目录校验成功并保存后，把音乐目录输入框与 p2chip 选项输入框都规范化为当前生效值，保证浏览态与生效配置一致。

## Capabilities

- `settings-session`（修改）

## Impact

- 仅影响 `internal/tui/keys.go` 的 `settingsReloadLibrary` 与 `settings-session` 规格。

## Non-Goals

- 不改变目录校验失败或空输入的既有恢复逻辑。
- 不改变重扫本身的行为。

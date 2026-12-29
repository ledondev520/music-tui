## Why

在设置面板切换语言时，`settingsActivateField` 只刷新了 `searchInput.Placeholder`，但没有刷新其他已初始化为当前语言占位符的输入框：

- 歌单命名输入框 `nameInput.Placeholder`（在新歌单流程中设为 `T("playlist_new_prompt")`）在切换语言后仍是旧语言的占位符，直到下次重新进入新建流程才更新；
- 歌单内联「添加曲目」输入框 `addInput.Placeholder` 与搜索输入框共用 `search_placeholder`，切换语言后仍显示旧语言；
- `musicDirInput` 与 `settingsInput` 的占位符是语言无关的路径/示例参数，无需刷新。

## What Changes

- 抽取 `App.refreshLocalizedPlaceholders()`，更新 `searchInput`、`addInput`、`nameInput` 的占位符为当前语言的 `T(...)`；在 `settingsActivateField` 切换语言后调用。
- `nameInput` 若当前处于重命名流程（`inputMode == playlistInputRename`）应使用重命名提示，其余情况用新建提示；与 `keys_playlist.go` 保持一致。
- 新增测试：切换语言后 `searchInput`、`addInput`、`nameInput` 占位符均为新语言，且重命名流程下是重命名提示。
- 更新 `settings-session` 规格「切换界面语言」场景。

## Capabilities

- `settings-session`：切换界面语言后所有可见输入占位符立即刷新。

## Impact

- 文件：`internal/tui/keys_settings.go`、`internal/tui/keys_handlers_test.go`、`openspec/specs/settings-session/spec.md`（通过 delta）。
- 不受影响：输入值、光标、面板布局，语言持久化。

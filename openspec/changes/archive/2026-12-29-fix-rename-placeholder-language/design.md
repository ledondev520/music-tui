## Context

`NewApp` 初始化占位符时使用当时的 `T(...)`；之后语言只通过 `settingsActivateField` 或 `applyGlobalPrefs` 变更。`NewApp` 在设置面板创建前运行，因此只有运行期切换需要刷新。

## Decisions

- `refreshLocalizedPlaceholders()` 设置：
  - `searchInput.Placeholder = T("search_placeholder")`
  - `addInput.Placeholder = T("search_placeholder")`
  - `nameInput.Placeholder`：`playlistInputRename` → `T("playlist_rename_prompt")`，否则 `T("playlist_new_prompt")`
- 在 `settingsActivateField` 语言分支的最后调用，替换现有单行 `a.searchInput.Placeholder = T(...)`。
- 备选：每个渲染函数调用时动态给 Placeholder 赋值——渲染有副作用且每帧写模型；否决。

## Risks / Trade-offs

- `addInput`/`nameInput` 在手工构造的 `&App{}` 测试中为零值 `textinput.Model`；给其 `Placeholder` 字段赋值是安全的（不调用 Focus/View）。

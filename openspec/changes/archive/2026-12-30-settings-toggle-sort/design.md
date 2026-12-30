# Design

- `settingsField` 追加 `settingsFieldSort`（在 `settingsFieldCollapsed` 之后、`settingsFieldCount` 之前）；`settingsRow` 追加 `settingsRowSort`；`settingsBodyPlan` 在 `settingsRowCollapsed` 后追加 `settingsRowSort`；`settingsFieldRows` 映射同步。
- `settingsActivateField` 的 `settingsFieldSort` 分支直接调用 `a.cycleSortOrder()`（与 `o` 完全一致），返回其 `tea.Cmd`；浏览态值渲染 `sortOrderLabel(a.sortOrder)`。
- 渲染复用现有 `rightModeLine`/`collapsedLine` 模式：读取 `settings_sort_label` 标签、计算 padding、`fieldLabel`/`fieldValue`/`buildFieldLine`，`rowText` 增加 `settingsRowSort` 分支。
- 现有测试 `TestSettingsFieldRowsMatchPlan` 与 `TestSettingsOverlayNavigationAndToggle` 同步更新覆盖新字段。

## 验证

- 新增 `internal/tui/settings_sort_test.go`: 切换并持久化、渲染值、导航到达、与 `o` 行为一致。
- 更新 phase5 / keys_handlers 测试；刷新 settings golden（若可见行变化）；全套门禁。

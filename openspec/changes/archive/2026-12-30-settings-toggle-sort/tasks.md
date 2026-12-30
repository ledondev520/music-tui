## 1. 实现

- [x] 1.1 `internal/tui/model.go`、`keys_settings.go`、`render_overlays.go`、`i18n.go`: 新增库排序字段（`settingsFieldSort`/`settingsRowSort`）、激活逻辑、渲染与本地化标签。
- [x] 1.2 更新 `phase5_test.go`、`keys_handlers_test.go` 的字段映射与导航断言。

## 2. 测试与验证

- [x] 2.1 `internal/tui/settings_sort_test.go`: 切换持久化、渲染值、导航。
- [x] 2.2 刷新 goldens；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。

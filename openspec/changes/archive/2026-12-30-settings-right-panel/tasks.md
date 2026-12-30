## 1. 实现

- [x] 1.1 `internal/tui/model.go`: 追加字段枚举、行枚举、布局计划与 `settingsFieldRows` 映射。
- [x] 1.2 `internal/tui/keys_settings.go`: `settingsActivateField` 切换并持久化两个新字段。
- [x] 1.3 `internal/tui/render_overlays.go`: 设置浮层 UI 分区渲染（含 TrueColor/ANSI/Ascii 一致）。
- [x] 1.4 `internal/tui/i18n.go`: 新分区与字段中英文案。

## 2. 测试与文档

- [x] 2.1 更新 `phase5_test.go` 字段计划与 `settings_row_test.go`；新增 `settings_right_panel_test.go`（导航、切换、持久化、渲染、Ascii 纯文本）。
- [x] 2.2 刷新 golden；README 设置行；CHANGELOG；全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；规格校验与归档。

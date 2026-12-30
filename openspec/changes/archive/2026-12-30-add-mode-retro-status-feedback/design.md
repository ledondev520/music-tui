## Design

- `playModeLabel(m)` 映射到 i18n 键；`retroStatusText(idx)` 用 `retroLabel(idx)`
  生成 `off` 或 `344`，模板 `Retro %s` / `Lo-Fi %s`。
- 在 `Update` 的 `playModeChangedMsg` 与 `retroChangedMsg` 分支调用
  `a.showTransient(T(...))` 辅助（新增）或直接写入两字段，保持与
  `lyrics_offset.go` 一致的写法。

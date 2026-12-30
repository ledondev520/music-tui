## Why

上一变更把 `render()` 改为调用 `renderUnclippedWidthSafe()` 后，
`renderUnclipped()` 包装函数已无任何调用方，`golangci-lint` 的 unused
检查报 1 个问题。删除该死代码恢复 0 issues 门禁。

## What Changes

- 删除 `internal/tui/render.go` 中未使用的 `renderUnclipped()` 包装。

## Impact

- 无行为变化；lint 0 issues（`skip_specs: true`）。

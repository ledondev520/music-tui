## Why

浮层内容宽度在计算可用宽度时把结果下限夹到 `minOverlayW`（28 列），但可用宽度本身来自 `W - 10`。当终端宽度小于 38 列时，浮层盒子（内容 + 边框 +内边距）宽度大于终端宽度，渲染结果溢出终端、边框错位。

## What Changes

- 浮层内容宽度 SHALL 先受可用宽度上限约束：当 `W - 边框 - 内边距 - 外边距` 小于最小浮层宽度时，取实际可用宽度（至少 1 列），不再强制使用 28 列导致溢出。

## Capabilities

- `app-shell`（修改）

## Impact

- 影响 `internal/tui/render_overlays.go` 的 `overlayInnerW` 与 `app-shell` 规格，以及相关窄终端渲染测试。

## Non-Goals

- 不调整正常宽度下的浮层宽度与布局。

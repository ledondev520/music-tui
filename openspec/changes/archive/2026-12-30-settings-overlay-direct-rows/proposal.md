# Proposal: settings-overlay-direct-rows

## Why

`BenchmarkRenderSettingsOverlay` 约 33–36 µs/op、45 allocs/op（Ascii profile）。CPU/alloc profile 显示：每帧 `renderScrollableOverlayLazy` 为每个可见行调用闭包 `clipRow` 做 `ContainsAny + strWidth`，随后 `renderOverlayBoxSized` 再次用 `strWidth` 扫描同一批行；`settingsRowLine` 在 Ascii profile 下无样式却仍走 lipgloss `Background().Width().Render()` 路径，每帧产生约 10 次 `termenv.Profile.Color`/`Builder` 分配；`fieldLabel`/`buildFieldLine` 在 fast 路径拼接多个中间字符串。均为纯实现优化，不改任何可见字符、布局或 SGR 序列。

## What Changes

- 新增 `overlayBoxRow{text, width}`（width<0 表示未测量），`renderScrollableOverlayLazy` 组装行时用 `clipRowMeasured` 顺带测量并携带宽度，`renderOverlayBoxRows` 直接复用，不再二次扫描；行切片使用栈上缓冲，消除 `all` 切片分配。
- `settingsRowLine` 增加 Ascii 快路径：无样式时对可容纳行直接补齐到 lineW（含控制字符或超宽行仍回退 lipgloss，保证逐字节一致）。
- `renderSettingsOverlay` fast 路径的 `fieldLabel` 与 `buildFieldLine` 单 builder 直接写入，避免 `strings.Repeat` 与多次拼接的中间分配。
- 规格：纯实现优化、无行为变化（`skip_specs: true`）。

### Non-Goals

- 不改变设置面板或任何浮层的布局、行顺序、文案或颜色。
- 不修改版本号。

## Impact

- `internal/tui/render.go`：`overlayBoxRow`、`hasOverlayControl`、`overlayBoxRowTexts`、`renderOverlayBoxRows`；`renderOverlayBoxSized` 改为复用。
- `internal/tui/render_overlays.go`：`settingsRowLine` Ascii 快路径、`renderSettingsOverlay` 标签/行构造、`clipRowMeasured`、`renderScrollableOverlayLazy`。
- 测试：`internal/tui/overlay_box_rows_test.go`。

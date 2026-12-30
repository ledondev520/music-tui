## Why

全屏视图下，body（面板宽度精确 = a.W）每行都满宽，但 `renderStatusBar()`
返回的一行只有 ~98 列，`joinVerticalLeft(body, status)` 因此无法走直接
拼接路径，必须逐行测量整个 body（30+ 行、每行含 ANSI 转义）来计算最宽
宽度并补齐状态栏。CPU profile 中 `joinVertical` 占全屏帧渲染的 ~20%。

## What Changes

- `renderStatusBar` 支持“填充到指定宽度 w”的变体（新增
  `renderStatusBarPad(w int) string`）：当 `w > 当前行宽` 时，在状态栏尾部
  用空格补到 `w` 列（与 `joinVerticalLeft` 的左对齐填充结果一致；
  背景色不影响——状态栏无整行背景）。`renderStatusBar()` 保持原样。
- 在 `renderFullscreen` 中：若 body 满宽（`blockLinesWidth(body, a.W)`），
  用 `renderStatusBarPad(a.W)` 生成满宽状态栏后直接 `body + "\n" + status`
  并置 `a.frameWidthSafe = true`，跳过 `joinVerticalLeft` 与 `clipToTerminal`。
- 若 body 未满宽，保留原 `joinVerticalLeft` 路径。

## Capabilities

无行为变化；输出字节一致（尾部空格只在原 join 也会补的位置出现）
（`skip_specs: true`）。

## Impact

- `internal/tui/render_statusbar.go`：新增 `renderStatusBarPad`。
- `internal/tui/render_player_full.go`：满宽快速拼接。
- `internal/tui/render.go`：fullscreen 分支返回 `a.frameWidthSafe`。
- `BenchmarkViewFullscreen10K` 预期 ns/op 明显下降；golden 不变。

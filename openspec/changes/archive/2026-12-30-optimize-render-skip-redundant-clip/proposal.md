## Why

`App.render()` 的管线是 `renderUnclipped → clipToTerminal → clipToTerminalHeight`。
每次渲染都要对整帧（通常 ~38KB / 53KB 文本）逐行扫描两次：
- `clipToTerminal` 对每一行做 `len(line) > a.W && strWidth(line) > a.W` 判断；
- 但对常规主视图（tab bar + body + status bar 三段都已被各自渲染函数
  精确 pad 到 `a.W`，`blockLinesWidth` 已在 `renderUnclipped` 中验证全宽）
  `renderUnclipped` 走的是快路径直接拼接，整帧每行宽度**已知**等于 a.W。
  这一事实可以在 `renderUnclipped` 返回时携带一个“宽度已验证”标志，
  使 `clipToTerminal` 跳过整帧扫描。

CPU profile 显示 `clipToTerminal` 占正常帧渲染的 ~17-19%（strWidth 调用
约占 19%），是全帧渲染第二热的位置。

## What Changes

- `renderUnclipped` 拆分为 `renderUnclippedChecked() (frame string, widthSafe bool)`（或新增内部返回标志的变体）：
  - 当走 `blockLinesWidth` 快路径（tab/body/status 均全宽）时 `widthSafe=true`；
  - 其他路径（overlay、fullscreen、fallback join）`widthSafe=false`，保持
    `clipToTerminal` 现有行为。
- `render()` 在 `widthSafe` 时跳过 `clipToTerminal`（只做 `clipToTerminalHeight`）。

## Capabilities

无行为变化；字节输出完全一致（`skip_specs: true`）。

## Impact

- `internal/tui/render.go`: `renderUnclipped` / `render`。
- 现有测试 `TestGoldenRender` 与 `normal_frame_direct_test.go` 等验证输出一致；
  `BenchmarkViewNormal10K` 预期 ns/op 明显下降。

## Why

`renderPanelBorder` 每次调用都重新构造并 `Style.Render` 顶边/底边字符串（`"╭" + strings.Repeat("─", innerW) + "╮"`）并 `strings.Split(content, "\n")`；`edge` 的 SGR 包裹逐帧重复。profile 中 `renderPanelBorder` 仍约占 `BenchmarkViewNormal10K` 的 14%。

## What Changes

- 缓存按 `innerW` 生成的已着色顶/底边字符串与左/右竖线（复用同一字符串，避免每次 `strings.Repeat` + `ansiStyled`）。
- 继续复用单遍 `measurePanelLines` 的行宽；拼装时不再重复 `strings.Split`：按宽度扫描时的换行位置逐行切片写出（或保持 Split 但使用 `sync.Map`/小数组缓存 glyph）。
- 视觉输出逐字节不变。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`
- 不受影响：所有渲染输出

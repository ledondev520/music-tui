## Why

`renderQueueOverlay` 每次渲染都为队列中的全部曲目构建并样式化一行（`fmt.Sprintf` + `findTrackByID` 复制曲目 + `padRight` + `style.Render`），随后才交给 `renderScrollableOverlay` 裁出可见窗口。200 首队列的基准约 1.4ms/帧、5342 allocs/op；1000 首甚至更长队列的渲染开销随队列长度线性增长，而实际可见只有十几行。参考成熟 TUI 播放器（如 cmus/ncmpcpp）的队列视图，渲染开销应只与视口高度相关。

## What Changes

- 新增按需行渲染的滚动浮层入口：只对可见窗口内的行调用调用方的行构造函数，并先计算窗口与滚动夹紧，再渲染可见行；`renderScrollableOverlay` 保留为其他浮层（帮助、信息、设置、添加歌单、删除确认）的现有入口。
- 队列浮层改用按需行渲染：只构建可见范围内的队列表项行（含选中高亮），空队列提示与滚动指示器行为保持不变。
- 不改变任何用户可见行为、布局、样式或滚动语义；新增测试验证可见行内容与旧实现一致、窗口外曲目不被构建、滚动后内容正确。

## Capabilities

无行为契约变化（纯内部渲染优化），标记 `skip_specs`。

## Impact

- 代码：`internal/tui/render_overlays.go`、`internal/tui/handlers_more_test.go`（或新增测试文件）
- 基准：`BenchmarkRenderQueueOverlay200` 的分配与耗时显著下降，且不再随队列长度线性增长。

## Context

`renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)` 先对全部 `bodyRows` 做 `lipgloss.MaxWidth` 裁剪，再按 `a.H` 计算 `bodyAvail`、夹紧 `ovlScrollRow`、截取可见切片、拼装标题/正文/提示并由 `styleOverlayBox` 包裹居中。队列浮层的 `bodyRows` 与 `a.ids` 一一对应（空队列时为一行提示），因此可以把「行数」与「第 i 行如何渲染」交给同一个滚动逻辑，而不必预先构建全部行。

## Decisions

- 将 `renderScrollableOverlay` 拆分为：计算可见窗口（`overlayWindow(total, titleRows, hintRows)` 返回 bodyAvail、offset、maxOffset）→ 对可见索引区间调用行构造函数 → 复用现有的裁剪、滚动指示器、拼装与居中逻辑。`renderScrollableOverlay` 仍接收预先构建的 `bodyRows`，对可见切片做同样的裁剪。
- 新增 `renderScrollableOverlayLazy(titleRows []string, total int, rowAt func(int) string, hintRows []string, innerW int) string`：`total==0` 时 `rowAt(0)` 可作为空态行；滚动夹紧与指示器（`↑`/`↓`）与现实现逐字节一致。
- 队列浮层：`total = len(a.ids)`（为 0 时用 1 行空态），`rowAt(i)` 仅当 `i` 为有效队列下标时查找曲目并渲染 `%2d  title · artist` 的选中/未选中样式行。为降低查找开销，用 `trackPos` 索引直接读取 `a.tracks[pos]` 而不是 `findTrackByID` 的曲目拷贝（缺失曲目仍显示 `queue_missing_track`）。
- 注意 `overlayBodyAvail` / `overlayBodyAvailFor` 的既有计算与 `renderScrollableOverlay` 的内部计算存在 1 行差异（保留现状，不在本次变更中修改翻页步长，避免行为变化）；队列行渲染窗口仍以渲染函数内部计算为准。
- 验证：现有队列浮层测试、golden 快照需保持通过；新增测试对短队列（可见全部）与长队列（需滚动）比较新旧 `renderQueueOverlay` 输出一致，并断言仅构建可见行（通过统计/探针行或对缺失曲目占位计数）。
- 基准：`BenchmarkRenderQueueOverlay200`（以及临时 1000 首对比）前后 `-benchmem`。

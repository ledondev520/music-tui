# Design: 队列浮层渲染热路径优化

## 帧内在场表

`renderQueueOverlay` 开头构建 `pos := make([]int, len(a.ids))` 或 `tracks := make([]*library.Track, len(a.ids))`，一次遍历 `a.ids` 调用 `a.trackPos(id)` 填表。`totalDur` 统计复用该表；`timeColW` 测量循环与 `rowAt` 渲染通过 `realIdx` 直接索引 `tracks[realIdx]`。表长度与 `a.ids` 一致，不改变渲染顺序。

## 行测量复用

`clipRowMeasured` 返回的 `overlayBoxRow{width}` 已在 `renderOverlayBoxRows` 中复用（width >= 0 时不重测）；queue 行文本为已知无控制字符的单行，可跳过 `ContainsAny`：`rowAt` 生成的文本不含 `\n\t\r`（标题与艺术家经 `DisplayTitle`/`displayArtist` 清洗），但为稳妥保留检查仅在宽度已测时避免重复调用。

## 验证

- `BenchmarkRenderQueueOverlay200` 前后 ns/op、allocs/op 对比。
- 全部 golden 不变。

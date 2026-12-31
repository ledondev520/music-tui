# Design: 渲染热路径减少重复宽度测量

## Context

正常视图一帧顺序：`renderSharedTrackList`（`renderPanelBorder` 内部已用 `measurePanelLinesInto` 得到每行宽）→ `renderMiniPlayer`（`centerBlock` 测宽后 `renderPanelBorder` 再测一次）→ `joinHorizontalTop`（再测两块每行宽）→ `renderUnclippedWidthSafe` 的 `blockLinesWidth(tab/body, a.W)`（再测一次）。

## Decisions

- **面板宽度标记**：`renderPanelBorderSized(content, innerW, innerH) (string, bool)` 在直接路径成功且每行补齐到 `innerW` 时返回 `true`；`renderPanelBorder` 保留原签名并丢弃标记。`renderSharedTrackList` 与 `renderMiniPlayer` 使用带标记变体，并把“本帧左侧面板每行恰好 `a.W` 行宽”的标记存到 `App`（`leftPanelWidthKnown` 等），由 `renderNormalBody`/`renderUnclippedWidthSafe` 使用。
- **失败回退**：`centerBlock` 无行宽输出时保持原逻辑；`measurePanelLinesInto` 失败回退 lipgloss 路径时标记为 false，帧级检查退回原 `blockLinesWidth`。
- **不变量**：任何标记为 true 的路径必须仍保证每行显示宽度计算与 `strWidth` 一致；golden 字节完全一致作为验收。
- **性能对比**：新增 `fast_join_bench_test.go`（类似 `fast_normal_frame_test.go`）比较优化前后；主指标 `BenchmarkViewNormal10K` 与 `BenchmarkViewFullscreen10K`。

## Alternatives

- 缓存整帧字符串：状态变化（游标、播放位置、tick）频繁失效，复杂度高，弃用。
- 修改 `strWidth` 本身：已是 ASCII 快速路径，进一步提升空间有限，先消除重复调用。

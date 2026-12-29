## Context

`renderAddTrackResults` 的循环体每行为 `a.trackRightColW(innerW, const leftFixW)` 和 `midAvail` 重新计算，与 `renderSharedTrackList` 相同，但列宽在整帧内恒定。

## Decisions

- 将计算提到 `for i := start; i < end; i++` 之前，保持相同的收缩规则（`midAvail < 4` 时收缩 rightColW）。

## Risks

- 无行为差异；等价性由既有宽度测试与 golden 覆盖。

## 决策

新增 `infoTarget()` 与 `likeTarget()` 保持同样的视图感知选择：Local 分组视图取选中分组第一首曲目；曲目列表经由当前 `TrackListContext` 的 `LikeTarget`（即光标曲目）取得；若该结果为空则回退到 `currentTrack`。渲染侧不再直接读取 `currentTrack`。

## 备选方案

- 仅在 `cursorTrack` 前判断 activeTab：逻辑分散且分组视图仍需单独处理。

## 取舍

复用已有目标解析路径，覆盖 Local、歌单曲目层级与分组视图，并补回归测试。

# Design: 共享最近播放 / 最常播放默认排序比较器

## 关键决策

- 两个比较器放在 `recent_top_sort.go` 现有共享比较器区域（`sortTitleCmp` 等附近），与 `compareTracksByField` 同风格。
- 各行直接用 `slices.SortStableFunc` 调共享比较器，不改变既有切片重排代码结构，最小化 diff。

## 备选方案

- 合并四个函数为统一 `sortRecent(default bool)`：需要同时处理光标、过滤与切片对齐差异，风险大于收益，放弃。

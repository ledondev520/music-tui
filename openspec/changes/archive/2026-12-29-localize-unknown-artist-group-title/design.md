## 决策

在 `groupTitle` 中复用 `groupSubtitle` 已有的判断：当标题为空或等于未标签哨兵 `Unknown Artist` 时，按当前视图返回本地化的 `unknown_album` / `unknown_artist`。分组数据（`Title`）保持原值，不影响分组键与排序。

## 备选方案

- 在 `buildTrackGroups` 中把空艺术家分组 Title 设为空：会改变分组数据语义且需同步调整专辑分组键，影响面更大。

## 取舍

仅在显示层本地化，改动最小，同时保持分组键稳定。

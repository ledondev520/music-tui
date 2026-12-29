## Context

`applyFilter` 的普通路径（无搜索无格式偏好无下钻）已复用缓存的恒等索引表；下钻路径仍为旧实现：

1. 遍历 `a.tracks` 把匹配下钻 ID 集合的曲目值复制到 `source`；
2. 对 `source` 调用 `selectTrackIndices`；
3. 再构建 `idToPos` 映射，把 `source` 内位置重映射回 `a.tracks` 位置。

## Decisions

- 新增 `selectDrilldownIndices(tracks, ids, raw, pref)`：一次遍历 `a.tracks`，对同时满足 `ids[id]` 和查询条件的原位置收集索引，再交给 `applyFormatPreferenceIndices(tracks, positions, pref)`。由于 `positions` 已是 `a.tracks` 的原位置，省略 `source` 拷贝和映射表。
- 保持与旧实现相同的顺序（按 `a.tracks` 顺序）与相同的 `parseSearchQuery`/`trackMatchesQuery`/`applyFormatPreferenceIndices` 语义。

## Alternatives

- 复用 `a.trackPosByID` 做映射：仍需先复制 `source` 并扫描两次，收益较小，放弃。

## Risks

- 行为等价：新增测试对比下钻过滤与旧路径（先复制 source 再 selectTrackIndices + 映射）在各查询与格式偏好下的结果一致。

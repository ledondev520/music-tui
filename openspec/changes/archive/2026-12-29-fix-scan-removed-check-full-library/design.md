## Context

`a.tracks` 为完整曲库，`a.filteredIdxs` 为过滤视图；`trackPos(id)` 通过 `trackPosByID` 缓存查询完整曲库位置（-1 表示不存在），`filteredPos(id)` 查询过滤视图。`scanDoneMsg` 在 `rebuildTrackPos()` 与 `applyFilter()` 之后判断当前曲目。

## Decisions

- 将判断改为：`if a.trackPos(a.currentTrack.ID) >= 0` 视为仍存在；其中 `if pos := a.filteredPos(...); pos >= 0 { a.cursorPos = pos }` 才更新光标；否则执行现有停止/清理路径。
- 备选：先检查完整曲库再检查过滤列表；与上等价且更易读。

## Risks / Trade-offs

- 无：曲目真正被删除时 `trackPos` 返回 -1，停止行为保持不变。

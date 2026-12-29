## Context

`trackRightColText(t)` = `t.Format() + " " + formatDuration(t.Duration)`；`formatDuration` 使用 `fmt.Sprintf("%02d:%02d", t/60, t%60)`。曲目集合仅在 `NewApp`/`seedLibraryTracks` 与 `scanDoneMsg` 中被替换，两处都调用 `rebuildTrackPos()`；过滤操作只改变 `filteredIdxs`。

## Decisions

- 在 `filter_index.go` 新增纯函数 `trackRightColWidth(t *library.Track) int`，用整数运算得到时长文本宽度（分钟至少两位，秒固定两位），避免分配。
- `rebuildTrackRightColW` 使用该函数；`rebuildFilteredPos` 仅在 `trackRightColMaxW == 0` 时调用（兼容直接构造 `App` 的测试）。
- 用测试断言对所有边界时长（0、59s、60s、9:59、10:00、59:59、60:00、99:59、100:00、599:59、1000:00）宽度计算与 `strWidth(trackRightColText)` 完全一致。

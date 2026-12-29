## Context

`renderSharedTrackList` 在 `searchActive` 时使用 `headerLines = 3`（输入行 + footer + 分割线），其余情况 2；`renderPlaylistAddPanel` 固定头 5 行（标题、分割线、输入行、footer、分割线）。`trackPageSize()` 固定为 `panelInnerH - 2`，只对普通曲目列表准确。

## Decisions

- 在 `layout.go` 增加 `searchPageSize()` 与 `addTracksPageSize()`，分别按 `panelInnerH() - 3` 与 `panelInnerH() - 5` 计算，并夹紧下限为 1（与 `trackPageSize` 风格一致）。
- 搜索与添加曲目的 `actionNavPageDown` / `actionNavPageUp` 使用各自步长。

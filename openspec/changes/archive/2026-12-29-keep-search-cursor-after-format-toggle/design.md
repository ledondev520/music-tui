## Context

`handleSearchAction` 的 `actionSearchPlay` 分支设置 `a.lastQuery = ""`，期望「再次输入同样查询时从首项开始」。但 `lastQuery` 同时用于 `applyFilter` 的 `queryChanged` 判断；清空后任何 `applyFilter` 调用（如格式偏好切换）都会认为查询从空变为当前值，从而把光标重置为 0。

## Decisions

- 保留 `lastQuery` 与搜索框当前值同步：`actionSearchPlay` 不清空 `lastQuery`。当用户重新打开搜索框再次输入同样字符时，`applyFilter` 的 `queryChanged` 仅在查询文本实际变化时触发；重新输入同一查询时若列表未变、光标已聚焦，保持现状可接受；若需「重新搜索从首项开始」，可在搜索框收到字符输入且查询变化（由空到值）时自然触发。
- 不修改 `applyFilter`，仅修正状态不一致。

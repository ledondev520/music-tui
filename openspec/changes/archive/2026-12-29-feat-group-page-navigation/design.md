## Context

`renderGroupList` 使用 `maxRows := innerH - headerLines`（`headerLines = 2`）计算可见分组行；`trackPageSize` 依赖窗口与面板宽度但不一定等于分组视图高度。`handleGroupAction` 目前只处理逐行与首尾。

## Decisions

- 新增 `App.groupPageSize() int` 返回 `max(1, panelInnerH()-2)`，与 `renderGroupList` 行数一致。
- `handleGroupAction` 增加 `actionNavPageDown` / `actionNavPageUp`：`groupCursor = clamp(groupCursor ± groupPageSize(), 0, len(groups)-1)`；空分组时 no-op。
- 键位绑定复用现有 `nav.page_down` / `nav.page_up`，在 `allScopes(...)` 中加入 `scopeGroup`。

## Risks / Trade-offs

- README 生成物会随键位表变化（需运行 `go generate ./...`），已在 tasks 中覆盖。

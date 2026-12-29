## Context

`actionSearch` 在 `globalAction` 中处理：设置 `activeOvl = overlaySearch`、聚焦 `searchInput`。输入查询时 `forwardToInput` 调用 `syncSearchLibraryView(true)`：若当前不是 Tracks 视图，把 `view` 记入 `prevView` 并切换到 Tracks，同时清空 `drilldown`。搜索结束（提交、取消、清除过滤）时 `syncSearchLibraryView(false)` 恢复 `prevView`。

## Decisions

- 只需在注册表 `library.search` 的 scope 列表中追加 `scopeGroup`（`scopeLocalGroups` 与 `scopeGroup` 同时入栈，绑定在 `scopeGroup` 即可覆盖分组视图）。
- 分组视图的 `handleGroupAction` 不拦截 `actionSearch`，`globalAction` 已处理；无需修改分发逻辑。
- 行为完全复用现有搜索切换/恢复流程，不引入新的视图状态字段。
- 更新 `keybinding-system` 中「分组视图不继承曲目层动作」的说明：`a`、`e`、`E` 仍不解析，`/`（`library.search`）作为视图级只读动作可在分组视图解析。

## Risks

- 分组视图下 `setLibraryView` 已有搜索态守卫；搜索态处于 Tracks 视图，无冲突。

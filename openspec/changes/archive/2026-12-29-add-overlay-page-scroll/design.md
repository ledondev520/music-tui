## Context

`overlayBodyAvail()` 返回浮层可见正文行数（`H - 10`，至少 1），队列浮层翻页使用该值。帮助/信息浮层共用 `handleOverlayScrollAction`，目前只处理 `actionNavDown`/`actionNavUp` 的 ±1 行滚动，`scrollOverlay(delta)` 仅把负数夹到 0，上限由 `renderScrollableOverlay` 在渲染时 clamp 并写回。

## Decisions

- 在 `handleOverlayScrollAction` 中新增 `actionNavPageDown` / `actionNavPageUp` 分支：`a.scrollOverlay(±a.overlayBodyAvail())`。复用现有 clamp 机制，不引入额外状态。
- 键位绑定复用现有 `nav.page_down` / `nav.page_up`，在 `allScopes(...)` 中加入 `scopeOverlayHelp`、`scopeOverlayInfo`。
- 不新增 ActionID 或文案，帮助/信息浮层 footer 不变。

## Risks / Trade-offs

- 无。帮助/信息浮层不在 README 生成的键位表中，README 无变更。

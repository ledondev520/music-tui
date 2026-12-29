## Context

`renderPlaylistListLevel` 使用 `maxRows := innerH - headerLines - inputLines` 渲染歌单列表；`panelInnerH()` 为面板内部可用高度。现有逐行/首尾移动动作都调用 `syncPlaylistRowMarquee()` 刷新选中行跑马灯。

## Decisions

- 翻页步长复用 `a.trackPageSize()`（`panelInnerH() - 2` 头部行，至少 1），与曲目列表、分组视图、队列浮层保持同一「一个视口」语义。
- `handlePlaylistListAction` 增加 `actionNavPageDown` / `actionNavPageUp`：`listCursor = clamp(listCursor ± trackPageSize(), 0, len(playlists)-1)`；空列表时 no-op；移动后调用 `syncPlaylistRowMarquee()`，与 `actionNavDown` / `actionNavUp` 行为一致。
- 键位绑定复用现有 `nav.page_down` / `nav.page_up`，在 `allScopes(...)` 中加入 `scopePlaylistList`。

## Risks / Trade-offs

- README 生成物会随键位表变化（需运行 `go generate ./...`），已在 tasks 中覆盖。
- 内联输入态（新建/重命名）下可见列表行数减少，翻页步长仍按无输入态计算；接受与 `trackPageSize` 一致的近似，避免引入额外状态。

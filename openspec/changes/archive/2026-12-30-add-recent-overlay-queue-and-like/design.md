# Design

- 在 `keymap.go` 把 `scopeOverlayRecent` 加入 `actionQueueAppend`、`actionQueueInsert`、`actionLike` 的 Scopes 列表（仅浮层作用域，不影响其他页面）。
- `handleRecentAction` 新增分支：
  - `actionQueueAppend` / `actionQueueInsert`：取 `recentTracks[recentCursor]`；先 `findTrackByID` 校验曲目仍在曲库（缺失时静默忽略或提示 `queue_duplicate`？使用 `track_not_in_list` 语义不贴切，选择不操作并返回 nil）；然后调用 `a.enqueue(id, front)`，重复时显示 `queue_duplicate`，成功后显示 `queue_added_next`/`queue_added_back` 并设置 `statusMsgExpiry`（复用 `enqueueCursor` 的提示逻辑，抽出 `enqueueWithFeedback(track, front)` 共用于 `enqueueCursor` 与浮层）。
  - `actionLike`：取选中历史曲目，返回 `a.cmdToggleFavorite(*t)`；不关闭浮层。
- 抽出 `enqueueTrackFeedback(track library.Track, front bool) tea.Cmd` 供 `enqueueCursor` 与最近播放浮层共用，避免两套提示文案漂移。
- Footer：非空历史 `{actionReplayPlaySel, actionQueueAppend, actionLike, actionReplayClear, actionReplayClose}`；空历史仍为 `{actionReplayClose}`（沿用历史长度判断）。
- 历史浮层打开时按 `e/E/L` 不影响浮层光标与滚动；状态栏提示按既有 2 秒过期。

## 规格与文档

- `playback-history` 增加「最近播放浮层的入队与收藏」要求及场景（入队到队尾、下一首、重复提示、收藏切换、缺失曲目、空历史无这些动作）。
- `keybinding-system` 的「最近播放键位绑定」补充浮层内 `e/E/L` 解析要求（作为新增 Requirement，不改动已有场景）。

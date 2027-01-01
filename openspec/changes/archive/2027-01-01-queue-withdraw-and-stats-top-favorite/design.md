# 设计

## 决策

- **入队撤销**：`undoQueueEnqueueOp` 已存在于 `undoQueueClear` 类型中；`enqueueTrackFeedback` 与分组/歌单/重复曲目等整批入队调用点已经 `captureQueueUndo(undoQueueEnqueueOp)` + `commitQueueUndo(snap)`（若无操作则不提交）。本次核对 `undoQueueClear` 对 `undoQueueEnqueueOp` 的恢复逻辑：恢复快照 `ids` 与光标并夹紧，清空 `undoClear`。逐条入队 `enqueueTrackFeedback` 在成功入队后提交快照，失败（已在队列）不覆盖旧快照；`E`（头插）与 `e`（尾加）同样可撤销。
- **收藏标记**：`renderListeningStatsTopRow` 的 `favMark`/`favOK` 参数已存在；艺术家行以该艺术家（规范化名称）的曲目是否任意收藏判定，专辑行以该专辑+专辑艺术家组合的曲目是否任意收藏判定；计算使用 `a.lsTracks`（当前加载曲库）与 `a.favoriteSet`，未加载时 `favoriteMark` 规则不变。为了对每个区块行计算，新增 `listeningStatsArtistFavorites` / `listeningStatsAlbumFavorites` 辅助函数，结果仅依赖收藏集合，`L` 切换后直接重新渲染。

## 备选方案

- 只显示区块首曲目的收藏状态：语义不直观，放弃；采用「该组任一成员收藏即实心」。

## 文档职责

- 行为契约：`openspec/specs/playback-queue/spec.md`、`openspec/specs/playback-history/spec.md`、`openspec/specs/library-browsing/spec.md`。
- 用户文档：`README.md` 收听统计与队列功能行。
- 变更记录：`CHANGELOG.md`。

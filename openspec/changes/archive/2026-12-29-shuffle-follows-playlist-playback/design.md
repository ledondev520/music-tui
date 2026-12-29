## Context

`applyFilter` 在重建 `filteredIdxs` 后执行 `a.shuffleIDs = nil`，而 `playlistPlayMsg` 直接替换 `filteredIdxs`（歌单顺序）却没有清空 `shuffleIDs`。`nextTrackPos` 的随机分支只在 `len(a.shuffleIDs) == 0` 时调用 `rebuildShuffleIDs()`，因此旧的 Local 洗牌序列会继续生效。

## Decisions

- 在 `playlistPlayMsg` 成功替换 `filteredIdxs` 后执行 `a.shuffleIDs = nil`，与 `applyFilter` 的失效策略一致，由下一次随机选曲懒重建。
- 不在 `playlistPlayMsg` 里立即重建：用户可能并未处于随机模式，避免无谓分配；懒重建已由 `nextTrackPos` 覆盖。

## Risks / Trade-offs

- 无。随机序列本来就不承诺跨列表变化保持稳定。

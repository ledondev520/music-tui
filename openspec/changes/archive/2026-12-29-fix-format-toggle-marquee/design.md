## Context

`settingsFieldFormat` 分支只做循环、持久化与 `applyFilter()`。`applyFilter()` 只重建 `filteredIdxs` 并夹紧 `cursorPos`，不会更新 `mqRow`；`mqRow` 由移动光标、切换视图、搜索等路径单独调用 `syncRowMarquee()` 更新。

## Decisions

- 在 `applyFilter()` 成功后调用 `a.syncRowMarquee()`，与 `keys_search.go`、`restoreLocalFilter` 等现有调用路径一致。
- 当 `a.addingTracks` 为真时调用 `a.applyAddFilter()`，与 `scanDoneMsg` 刷新面板的做法一致。
- 备选：把 `syncRowMarquee()` 放进 `applyFilter()` 内部——多数调用方（搜索输入、曲目更新）会重复调用，且 `applyFilter` 在仅更新过滤时也会写 marquee；保持显式调用较清晰。

## Risks / Trade-offs

- 无：`syncRowMarquee()` 已对 nil marquee 安全，空列表会清空文本。

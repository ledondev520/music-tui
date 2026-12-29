## Context

`popPlayableQueueID` 循环移除 `a.ids[0]` 直到找到仍在曲库中的 ID 并返回；仅在队列耗尽调用 `clampQueueCursor()`。队列浮层保持打开时，切歌仍会调用该函数，因此 `cursor` 可能大于等于新的 `len(a.ids)`。

## Decisions

- 在 `popPlayableQueueID` 返回前统一调用 `a.clampQueueCursor()`（无论是否找到可播放 ID），保证队列浮层渲染与导航始终有合法光标。
- 不改动 `queue.go` 的其他逻辑，不改变队列内容。

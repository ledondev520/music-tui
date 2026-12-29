## Context

`playAt` 当前第一步 `old := p.stopCurrent()` 会清空 p 状态并 `speaker.Clear()`，之后 `src.Open` 失败时旧流也被 Close。开新文件期间旧流继续播放没有副作用（本地文件打开为同步快速调用）。

## Decisions

- 将 `src.Open` 及 seek/重采样准备移到 `stopCurrent` 之前；失败直接返回，不改任何播放器字段。
- 成功路径保持原有顺序：`old := p.stopCurrent()` → 构造 retro/ctrl/vol → `p.mu` 下写入新状态 → `speaker.Play` → 关闭 old。
- 备选：回滚恢复旧流——需要保存旧流和位置，复杂且会引入额外 seek 误差；顺序调整最简。

## Risks / Trade-offs

- 极端情况下旧曲目在打开新流期间自然结束，`stopCurrent` 返回 nil，回调逻辑仍按既有分支工作；无额外风险。

## Context

`cmdPlayNext` 先解析 `basePos`（当前曲目在过滤列表中的位置，找不到时回退 0），随后按模式计算下一位置。回退值 0 与真实位置 0 混用，导致「下一首」计算把首项当成当前项再前进一格。

## Goals / Non-Goals

- Goals：当前曲目不可见或未播放时，下一首从过滤列表首项开始；随机模式不跳过洗牌序列首项。
- Non-Goals：不改变当前曲目可见时的模式语义；不调整上一曲行为。

## Decisions

- 增加 `currentInList` 布尔值，仅在 `filteredPos(currentTrack.ID) >= 0` 时为真。
- 顺序/循环模式在 `!currentInList` 时直接返回 `cmdPlayTrack(0)`；顺序模式的「末尾停止」判断只对 `currentInList` 生效。
- 单曲模式沿用 `nextPos = basePos`（不可见时为 0），与首项语义一致。
- 随机模式用 `shufflePos := -1` 标记未找到；找到时前进一格（可触发重洗），未找到时从索引 0 开始遍历跳过不在过滤列表的 ID。
- 备选：把「不可见」分支统一放在 switch 之前返回首项——但随机模式应保持随机而非固定首项，否决。

## Risks / Trade-offs

- 低风险：仅影响当前曲目被过滤隐藏或未播放时按下一首的行为，与规格一致。

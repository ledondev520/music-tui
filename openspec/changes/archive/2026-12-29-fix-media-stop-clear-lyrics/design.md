## Context

当前切歌 `playResultMsg` 中内联重置以下字段：`lines`、`activeIdx`、`prevActiveIdx`、`trackID`、`synced`、`offset`、`maxTextW`、`lyricsLoading`、`browseCenterIdx`、`browseTicks`、`browseExpired`。停止/移除曲目的三条路径只改了 `currentTrack`。

## Goals / Non-Goals

- Goals：所有把 `currentTrack` 置空的路径都复用同一歌词清理逻辑，避免残留。
- Non-Goals：不改 `playResultMsg`（成功后加载歌词的行为）；不清理播放队列与歌单。

## Decisions

- 新增 `func (a *App) clearLyricsState()`，复位的字段集合与 `playResultMsg` 开头完全一致（`offset=0`、`maxTextW=0`、`lyricsLoading=false`）；在 `playResultMsg` 中改为调用它，消除重复。
- `media_stop`、`scanDoneMsg`（当前曲目被移除）额外设置 `a.isFavorite = false` 并 `a.syncMarquees()`（后者 `currentTrack == nil` 时已清空主跑马灯）。
- 备选：只在渲染层判断 `currentTrack == nil` 隐藏歌词——底层残留仍会在其他状态计算（`syncLyricsActive`、tick）中访问旧数据，否决。

## Risks / Trade-offs

- 低风险：仅影响曲目停止后的展示状态。

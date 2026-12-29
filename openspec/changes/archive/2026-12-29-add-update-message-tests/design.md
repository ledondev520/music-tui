## Context

`Update` 中许多分支需要 `mq*` marquee、`searchInput`、`progressBar`、`lyricsVP` 等子模型。可以复用 `newGoldenApp(t)`（完整初始化、无 player）或 `testApp()` 补齐所需字段。

## Goals / Non-Goals

- Goals：对每个核心消息验证状态与返回 Cmd；不依赖真实播放器与音频设备。
- Non-Goals：不测 `tea.Program` 事件循环；不触发真实 p2chip。

## Decisions

- 使用 `newGoldenApp(t)` 作为基础 App（无 player，无 store，但已设置 `musicDir`、`W/H`、`progressBar`、`searchInput`、`marquee`、`tracks`）。
- `playResultMsg` 需要 nil provider 安全（上一轮已守卫），断言 `lyricsLoading == false`。
- `playlistPlayMsg` 通过 `Update` 返回的 Cmd 调用得到 `playResultMsg`（nil player 时 `cmdPlayTrackValue` 返回 `noopMsg`，所以 `tea.Batch` 不产生副作用）；直接验证 `filteredIdxs` 与 `cursorPos`。
- `tickMsg` 验证过期 `statusMsg` 被清空与 `browseTicks` 累加至 `browseExpired`。

## Risks / Trade-offs

- 低风险：仅新增测试。

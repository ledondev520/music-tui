## Context

Bubble Tea 的 `tea.SetWindowTitle(title)` 返回一个内部消息，由 Program 在调用 `Update` 之前转成 OSC 2 序列发给终端；它不是 state 写入，因此在 `Update` 中返回命令符合并发约束。

## Decisions

- **标题格式**：`▶` / `⏸` 后接 `Title · Artist`，再加 ` — music-tui` 后缀。无曲目时为 `music-tui`。标题与艺术家复用 `DisplayTitle()` 与 `displayArtist()`（已做控制字符清洗与本地化未知艺术家）。
- **去重**：`App` 保存 `windowTitle` 上次下发值，`windowTitleCmd()` 仅当期望标题变化时返回命令，避免每次 tick 重复发送 OSC 序列。
- **触发点**：`Init`（设置初始标题）、`playResultMsg`（切歌/恢复会话）、`playbackEndedMsg`（顺序播完）、媒体停止键、`tickMsg`（覆盖暂停/继续等异步状态变化）。
- **播放器为空（测试/无头）**：状态按非播放处理，标题仍反映曲目信息，测试可确定性断言。

## Risks

- 极端终端不支持 OSC 2 时会被忽略，无副作用；标题不含控制字符。

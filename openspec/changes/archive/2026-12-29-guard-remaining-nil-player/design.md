## Context

`App` 在测试中常以 `&App{}` 构造；Cmd 闭包通常在 `tea.Cmd` 执行时被直接调用。未守卫的 `a.player` 调用把“无 player”变成了 panic 而不是安全 no-op。

## Goals / Non-Goals

- Goals：所有可能被测试/离屏路径触发的 player 调用都有 nil 守卫；行为与有 player 时完全一致。
- Non-Goals：不引入播放器接口抽象；不改变 `Player` 本身。

## Decisions

- 播放/跳转 Cmd 在闭包内检查 nil 并返回 `noopMsg`，而不是在构造时返回 nil：`TestAdvanceTakesQueueBeforePlayMode` 等现有测试在无 player 时断言 `cmdAdvance()` 非 nil。
- `cmdRestoreSession` 在 nil player 时返回 nil（不消费 session），由 Init 路径使用，不依赖非 nil 语义。
- `stopPlayer` 统一 `player != nil` 判断，`cmdQuit` 与媒体停止共用。
- `Update(chip8DoneMsg)` 在 nil player 时将 `chipBusy/chipConverting` 解锁并结束，不安排 crossfade，避免状态锁死。

## Risks / Trade-offs

- 低风险：仅对非法状态下加保护。

## Context

`speaker` 的 `Lock/Clear` 在未 `Init` 时对全局零值 mixer 也可安全调用，只有实际播放解码流才需要设备。因此不触发流队列的 Player 方法可以直接单测。

## Goals / Non-Goals

- Goals：锁住 Player 状态迁移与错误返回语义，零 sleep、零设备依赖。
- Non-Goals：不测试 `speaker.Init` 成功路径；不伪造全局 speaker 状态。

## Decisions

- 测试用 `&Player{volume: 1.0, state: StateStopped}`，不调用 `NewPlayer`，避免进程级 speaker 初始化副作用。
- 错误路径使用 `t.TempDir()` 下的缺失文件与 `.xyz` 扩展。

## Risks / Trade-offs

- 低风险：仅新增测试文件。

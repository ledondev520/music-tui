## Context

测试中 `audio.NewPlayer` 依赖全局 speaker，不可在单测里反复初始化；现有 `updateApp`/`testApp` 都是手工构造 `&App{}`，跳过 `NewApp`，导致 `NewApp` 的偏好恢复、会话字段、临时目录、Favorites 等装配逻辑从未被执行。

## Decisions

- 仅加 `if player != nil` 守卫，不引入接口抽象（非目标：播放器抽象，收益低且改动面大）。
- 测试结束时调用 `Cleanup` 并断言临时目录已删除；同时恢复全局语言/图标集。

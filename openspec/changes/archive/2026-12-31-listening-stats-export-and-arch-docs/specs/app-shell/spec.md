## ADDED Requirements

### Requirement: 架构文档状态归属表覆盖浮层状态组

`ARCHITECTURE.md` 的 TUI 状态模型表 SHALL 为 `App` 嵌入的每个状态组各列一行，包括最近播放、最常播放、重复曲目报告与收听统计浮层的状态组，并说明浮层快照在关闭时丢弃。

#### Scenario: 状态组表完整

- **WHEN** 检查 `ARCHITECTURE.md` 的状态模型表
- **THEN** 表中出现 `RecentState`、`TopPlayedState`、`DuplicatesState` 与 `ListeningStatsState` 行，且包含关闭浮层丢弃快照的说明

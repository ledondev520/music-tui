## ADDED Requirements

### Requirement: 浮层曲目信息键位

键位注册表 SHALL 在队列浮层（overlay.queue）、最近播放浮层（overlay.recent）与最常播放浮层（overlay.top_played）作用域把 `library.track_info` 绑定到 `i`，与本地曲库曲目层保持同一物理键；帮助浮层与 README 生成键位表 SHALL 列出这些绑定。信息浮层内 `i` 仍解析为关闭动作而不触发 `library.track_info`，帮助浮层内 `i` 不被解析为 `library.track_info`。浮层 footer 既有槽位不变。

#### Scenario: 队列浮层按 i 查看曲目信息

- **WHEN** 队列浮层打开且用户按 `i`
- **THEN** 解析为 `library.track_info` 并打开以选中队列条目为目标的信息浮层
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 历史浮层按 i 查看曲目信息

- **WHEN** 最近播放或最常播放浮层打开且用户按 `i`
- **THEN** 解析为 `library.track_info` 并打开以当前选中行为目标的信息浮层

#### Scenario: 信息浮层内 i 仍为关闭

- **WHEN** 信息浮层打开时用户按 `i`
- **THEN** 解析为关闭动作（`overlay.cancel` 或 `overlay.info_close`）并关闭信息浮层

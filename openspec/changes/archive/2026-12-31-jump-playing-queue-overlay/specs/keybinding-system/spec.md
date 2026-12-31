## ADDED Requirements

### Requirement: 浮层跳到正在播放键位

键位注册表 SHALL 在队列浮层（overlay.queue）、最近播放浮层（overlay.recent）与最常播放浮层（overlay.top_played）作用域把 `nav.jump_playing` 绑定到 `c`，与列表视图保持同一物理键；帮助浮层与 README 生成键位表 SHALL 列出这些绑定。浮层 footer 的既有槽位不变，`c` 通过帮助浮层与 README 表可发现。

#### Scenario: 队列浮层按 c 跳到正在播放

- **WHEN** 队列浮层打开且用户按 `c`
- **THEN** 解析为 `nav.jump_playing` 并把光标移到正在播放的队列项

#### Scenario: 历史浮层按 c 跳到正在播放

- **WHEN** 最近播放或最常播放浮层打开且用户按 `c`
- **THEN** 解析为 `nav.jump_playing` 并把光标移到当前播放曲目所在行

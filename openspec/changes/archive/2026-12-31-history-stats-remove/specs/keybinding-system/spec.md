## ADDED Requirements

### Requirement: 最常播放移除键位

键位注册表 SHALL 在最常播放浮层作用域（overlay.top_played）把 `top_played.remove` 绑定到 `x`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 把该键解析为 `top_played.remove`（队列与最近播放浮层的 `x` 仍解析为各自的移除动作）；最常播放浮层非空时 footer 槽位（5 个）SHALL 保持不变。

#### Scenario: 最常播放浮层按 x 移除

- **WHEN** 用户在最常播放浮层按 `x`
- **THEN** 解析为 `top_played.remove`
- **AND** README 键位表列出该绑定

#### Scenario: 其他浮层键位不受影响

- **WHEN** 用户在队列浮层或最近播放浮层按 `x`
- **THEN** 分别解析为 `queue.remove` 与 `replay.remove`
- **AND** 最常播放浮层非空时 footer 仍为 5 个槽位

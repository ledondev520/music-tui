## ADDED Requirements

### Requirement: 最近播放移除键位

键位注册表 SHALL 在最近播放浮层作用域（overlay.recent）把 `replay.remove` 绑定到 `x`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。最近播放浮层非空时 footer SHALL 包含播放选中、入队、移除、清空与关闭提示（5 个槽位），空历史时只保留关闭；`library.like`（`L`）仍在该作用域可解析但不占 footer 槽位。

#### Scenario: 最近播放浮层按 x 移除

- **WHEN** 用户在最近播放浮层按 `x`
- **THEN** 解析为 `replay.remove`
- **AND** README 键位表列出该绑定

#### Scenario: footer 槽位顺序

- **WHEN** 最近播放浮层历史非空
- **THEN** footer 依次显示播放选中、入队、移除、清空与关闭
- **AND** `Esc` 位于最后

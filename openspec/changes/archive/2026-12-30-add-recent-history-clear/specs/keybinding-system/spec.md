## ADDED Requirements

### Requirement: 最近播放清空键位

键位注册表 SHALL 在最近播放浮层作用域下把 `replay.clear` 绑定到 `C`，且 `C` SHALL NOT 在其他作用域触发清空播放历史；帮助数据（描述文案）与 README 生成表 SHALL 包含该绑定。

#### Scenario: 浮层内按 C 清空

- **WHEN** 最近播放浮层打开且用户按 `C`
- **THEN** 触发 `replay.clear`

#### Scenario: 其他视图按 C 不触发历史清空

- **WHEN** 用户在曲库或歌单视图按 `C`
- **THEN** 不触发 `replay.clear`
- **AND** 播放历史保持不变

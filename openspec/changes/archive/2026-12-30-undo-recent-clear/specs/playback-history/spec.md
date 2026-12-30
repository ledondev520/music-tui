## ADDED Requirements

### Requirement: 撤销历史清空与移除

最近播放浮层中触发 `replay.clear` 或 `replay.remove` 后 5 秒内，触发 `replay.undo` SHALL 恢复操作前的历史：清空撤销 SHALL 恢复全部条目及其原始播放时间；移除撤销 SHALL 把该条目放回原位置并恢复原始播放时间；排序与相对时间显示 SHALL 与操作前一致，状态栏显示本地化恢复提示。超过 5 秒、无撤销记录、或撤销前历史已被其他操作改变时 SHALL 不写库并显示本地化撤销已过期提示。累计播放统计 SHALL 不受影响。再次清空或移除以及成功播放新曲目会覆盖或失效旧撤销记录。

#### Scenario: 清空后撤销

- **WHEN** 最近播放浮层非空时用户触发 `replay.clear` 并在 5 秒内触发 `replay.undo`
- **THEN** 浮层恢复操作前的全部条目与顺序
- **AND** 各条目的相对播放时间与清空前一致
- **AND** 状态栏显示恢复提示

#### Scenario: 移除后撤销原位

- **WHEN** 用户触发 `replay.remove` 移除第 2 行并在 5 秒内触发 `replay.undo`
- **THEN** 该曲目回到第 2 行且原始播放时间恢复
- **AND** 累计播放次数不变

#### Scenario: 超时或无记录

- **WHEN** 超过 5 秒或没有撤销记录时用户触发 `replay.undo`
- **THEN** 历史保持不变且状态栏提示撤销已过期

#### Scenario: 新播放使撤销失效

- **WHEN** 清空历史后成功播放一首新曲目，随后触发 `replay.undo`
- **THEN** 历史保持不变且状态栏提示撤销已过期

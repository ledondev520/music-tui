## ADDED Requirements

### Requirement: 撤销清空播放统计

最常播放浮层中触发 `top_played.clear` 后 5 秒内，触发 `top_played.undo_clear` SHALL 恢复清空前的全部累计播放统计（曲目、播放次数与最近播放时间）并持久化，顺序与光标位置 SHALL 与清空前一致，状态栏显示本地化恢复提示。超过 5 秒、没有撤销记录或撤销前统计已被改动（例如出现新的播放记录）时 SHALL 不写库并显示本地化撤销已过期提示。撤销清空 SHALL NOT 修改播放历史；再次清空统计会覆盖旧撤销记录。

#### Scenario: 清空后撤销

- **WHEN** 最常播放浮层非空时用户触发 `top_played.clear` 并在 5 秒内触发 `top_played.undo_clear`
- **THEN** 浮层恢复清空前的全部条目、播放次数与最近播放时间
- **AND** 状态栏显示恢复提示
- **AND** 重启或重新加载后统计仍存在

#### Scenario: 超时或无记录

- **WHEN** 超过 5 秒或没有撤销记录时用户触发 `top_played.undo_clear`
- **THEN** 统计保持不变且状态栏提示撤销已过期

#### Scenario: 新播放使撤销失效

- **WHEN** 清空统计后又产生了新的播放记录，随后触发 `top_played.undo_clear`
- **THEN** 新统计保持不变且状态栏提示撤销已过期

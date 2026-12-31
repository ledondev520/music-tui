## ADDED Requirements

### Requirement: 撤销浮层排序

最近播放浮层触发 `replay.sort` 后 5 秒内触发 `replay.undo`（或最常播放浮层触发 `top_played.sort` 后 5 秒内触发 `top_played.undo_clear`）SHALL 恢复排序前的显示顺序与光标位置并把排序方式恢复为默认，状态栏显示本地化排序恢复提示。排序快照与同层的清空/移除撤销共用同一 5 秒槽位且只保留最近一次操作；再次排序、移除或清空之后旧排序快照失效并提示撤销已过期，关闭浮层同样清空排序快照。

#### Scenario: 撤销最近播放排序

- **WHEN** 最近播放浮层按标题排序后 5 秒内触发 `replay.undo`
- **THEN** 条目恢复为按最近播放时间排列的顺序
- **AND** 光标回到排序前选中的曲目并显示排序恢复提示

#### Scenario: 连续排序只撤销最近一次

- **WHEN** 用户在最近播放浮层连续触发两次 `replay.sort` 后触发 `replay.undo`
- **THEN** 条目恢复到第二次排序之前的显示顺序

#### Scenario: 排序后列表改变使快照失效

- **WHEN** 用户触发 `replay.sort` 后又清空或移除了历史条目，再触发 `replay.undo`
- **THEN** 历史保持当前状态并提示撤销已过期

#### Scenario: 撤销最常播放排序

- **WHEN** 最常播放浮层按标题排序后 5 秒内触发 `top_played.undo_clear`
- **THEN** 条目恢复为按播放次数降序排列
- **AND** 光标回到排序前选中的曲目

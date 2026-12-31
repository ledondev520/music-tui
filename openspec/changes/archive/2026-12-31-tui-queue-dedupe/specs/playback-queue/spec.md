## ADDED Requirements

### Requirement: 队列去重

队列浮层中触发 `queue.dedupe` SHALL 移除队列中重复的曲目 ID，保留每个 ID 的首次出现与顺序（缺失曲目 ID 同样按首次保留）；触发时 SHALL 先清除过滤、光标复位到首行、状态栏显示包含移除数量的本地化瞬态提示（2 秒自动清除）。队列为空、只有 1 项或没有重复时触发 SHALL 无操作且不显示提示。去重后 5 秒内触发 `queue.undo_clear` SHALL 恢复去重前的完整队列顺序与光标；队列随后被其他操作改变或超时 SHALL 不再恢复并提示撤销已过期。去重 SHALL NOT 影响当前播放、播放模式或歌单。

#### Scenario: 去除重复条目

- **WHEN** 队列为 t1、t2、t1、t3、t2 且用户触发 `queue.dedupe`
- **THEN** 队列变为 t1、t2、t3，光标位于首行，状态栏显示 `Removed 2 duplicate tracks from the queue`（中文界面为本地化文案）

#### Scenario: 无重复与单项

- **WHEN** 队列没有重复项或只有 1 项时触发 `queue.dedupe`
- **THEN** 队列不变且状态栏不显示提示

#### Scenario: 撤销去重

- **WHEN** 用户触发 `queue.dedupe` 后 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为去重前的完整顺序与光标

#### Scenario: 过滤状态

- **WHEN** 队列浮层过滤生效时用户触发 `queue.dedupe`
- **THEN** 过滤被清除，队列按去重结果显示

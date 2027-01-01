## MODIFIED Requirements

### Requirement: 队列入队撤销

通过 `queue.append` 或 `queue.insert_next` 成功入队曲目（来源不限：曲目列表、最近播放浮层、最常播放浮层、收听统计浮层）或通过分组、歌单、重复曲目报告的整批入队新增了队列条目后，SHALL 在 5 秒内允许通过 `queue.undo_clear` 撤销该次入队：队列恢复为入队前的完整顺序与光标位置并显示本地化恢复提示。重复入队（未新增条目）SHALL NOT 改变已有的待撤销快照。入队后又发生其他入队、移除、移动、重排、清空或播放消费，或超过 5 秒时，撤销 SHALL 提示已过期且队列不变。

#### Scenario: 撤销队尾入队

- **WHEN** 队列含 A、B，用户触发 `queue.append` 加入 C 后在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为 A、B 且光标回到入队前位置
- **AND** 状态栏显示恢复提示

#### Scenario: 撤销下一首播放

- **WHEN** 队列含 A、B，用户触发 `queue.insert_next` 加入 C 后触发 `queue.undo_clear`
- **THEN** 队列恢复为 A、B 且 C 不再排在首位

#### Scenario: 重复入队不改快照

- **WHEN** 队列含 A 且用户对已在队列中的 A 再次触发 `queue.append`
- **THEN** 队列不变且待撤销快照保持原样

#### Scenario: 入队后队列改动则过期

- **WHEN** 入队成功后用户又对队列做了其他改动（如再入队或移除），随后触发 `queue.undo_clear`
- **THEN** 队列保持当前状态不变并提示撤销已过期

#### Scenario: 撤销整批入队

- **WHEN** 队列含 A，用户在分组视图触发 `library.queue_group_append` 新增两首曲目后在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为仅含 A 且光标回到入队前位置
- **AND** 整批曲目全部已在队列中未新增条目时不改变已有待撤销快照

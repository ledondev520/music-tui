## MODIFIED Requirements

### Requirement: 队列面板

触发 `queue.open` SHALL 打开队列面板，显示顺序与当前位置；每行 SHALL 在右侧显示曲目时长（缺失曲目或时长未知时不显示但保持对齐），宽度不足时丢弃时长列而不截断标题；标题行 SHALL 在宽度允许时显示队列总时长（仅统计仍在库中的曲目）。面板支持逐行移动、首尾跳转、按可见高度翻页、移除选中项、移动选中项、随机重排、播放选中项与清空；触发 `queue.close` SHALL 关闭面板。重新打开队列面板 SHALL 夹紧光标到当前队列范围并保持选中项可见，SHALL NOT 重置已选中的队列项。清空、移除或随机重排后 SHALL 在 5 秒内允许通过 `queue.undo_clear` 恢复操作前的完整队列顺序与光标并显示本地化恢复提示；超过 5 秒、清空后队列已非空、移除或重排后队列又被其他操作改变，或队列被消费/播放后 SHALL 不再恢复并提示撤销已过期；没有撤销记录时触发 `queue.undo_clear` SHALL 不改动队列并提示无可撤销操作。

#### Scenario: 移除队列项

- **WHEN** 队列面板打开且用户触发 `queue.remove`
- **THEN** 选中项从队列移除，光标保持有效

#### Scenario: 移除后撤销

- **WHEN** 队列面板打开且用户触发 `queue.remove` 并在 5 秒内触发 `queue.undo_clear`
- **THEN** 被移除项回到原位置，队列恢复为移除前的顺序与光标位置
- **AND** 状态栏显示恢复提示

#### Scenario: 移除后队列被改动不恢复

- **WHEN** 用户移除选中项后 5 秒内又对队列做了其他改动（入队、移动或再次移除），随后触发 `queue.undo_clear`
- **THEN** 队列保持当前状态不变
- **AND** 状态栏提示撤销已过期

#### Scenario: 清空队列

- **WHEN** 用户触发 `queue.clear`
- **THEN** 队列清空，当前播放不受影响

#### Scenario: 清空后撤销

- **WHEN** 队列面板打开且队列含多首曲目，用户触发 `queue.clear` 并在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为清空前的完整顺序与光标位置
- **AND** 状态栏显示恢复提示

#### Scenario: 撤销超时或队列已变化

- **WHEN** 清空队列超过 5 秒后触发 `queue.undo_clear`，或清空后队列已重新入队了曲目，或在清空后触发了播放选中/队首消费
- **THEN** 队列保持当前状态不变
- **AND** 状态栏提示撤销已过期

#### Scenario: 无撤销记录

- **WHEN** 队列浮层打开且没有撤销记录时用户触发 `queue.undo_clear`
- **THEN** 队列保持不变并提示无可撤销操作

#### Scenario: 关闭面板

- **WHEN** 用户触发 `queue.close`
- **THEN** 面板关闭且队列内容保持不变

#### Scenario: 翻页

- **WHEN** 队列面板打开且用户触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 光标按浮层可见高度向下或向上移动
- **AND** 光标始终限制在队列有效范围内并保持可见

#### Scenario: 重新打开队列保留光标

- **WHEN** 用户在队列面板选中第 2 项后关闭面板，再次触发 `queue.open`
- **THEN** 光标仍位于第 2 项
- **AND** 选中项在浮层可见范围内

#### Scenario: 队列缩短后打开夹紧光标

- **WHEN** 队列长度小于光标保存位置时用户触发 `queue.open`
- **THEN** 光标被夹紧到队列最后一项
- **AND** 不出现越界选中或空行高亮

#### Scenario: 移动队列项

- **WHEN** 队列面板打开且用户触发 `queue.move_down` 或 `queue.move_up`
- **THEN** 选中项与相邻项交换顺序，光标跟随该曲目移动
- **AND** 首项触发 `queue.move_up` 或末项触发 `queue.move_down` 时队列顺序不变

#### Scenario: 移动后关闭面板保留新顺序

- **WHEN** 用户在队列面板移动选中项后关闭面板并再次打开
- **THEN** 队列按移动后的顺序显示
- **AND** 光标仍位于被移动的曲目

#### Scenario: 播放选中队列项

- **WHEN** 队列面板打开且用户触发 `queue.play_selected`
- **THEN** 播放光标选中的曲目
- **AND** 该曲目与其之前的队列项从队列移除
- **AND** 面板关闭且光标夹紧到剩余队列范围

#### Scenario: 播放已缺失的队列项

- **WHEN** 光标选中的队列项已不在曲库中且用户触发 `queue.play_selected`
- **THEN** 不开始播放且队列保持不变
- **AND** 状态栏显示该曲目缺失的提示

#### Scenario: 队列显示曲目与总时长

- **WHEN** 队列中包含带时长的曲目，用户打开队列面板
- **THEN** 每行右侧显示该曲目时长，缺失或时长未知的行不显示时长但列对齐
- **AND** 标题行在宽度允许时显示队列总时长（只计入仍在库中的曲目）

#### Scenario: 窄宽度丢弃时长列

- **WHEN** 终端宽度不足以同时容纳序号、标题与时长列
- **THEN** 时长列被丢弃，标题文本保持完整且不溢出

## ADDED Requirements

### Requirement: 队列随机重排

队列浮层中触发 `queue.shuffle` SHALL 将当前队列条目的顺序随机打乱（Fisher-Yates）：打乱后 SHALL 包含与打乱前完全相同的曲目集合，队列长度不变，缺失曲目条目保留在原队列中参与打乱；过滤生效时 SHALL 先清除过滤；队列不超过 1 项时触发 SHALL 无操作且不显示提示。打乱后光标 SHALL 复位到首行，状态栏 SHALL 显示包含队列长度的本地化瞬态提示（2 秒自动清除）。打乱 SHALL NOT 影响当前播放、播放模式或歌单。

#### Scenario: 随机重排队列

- **WHEN** 队列包含 5 首曲目且用户触发 `queue.shuffle`
- **THEN** 队列顺序改变且曲目集合与长度不变
- **AND** 状态栏显示重排提示且光标位于首行

#### Scenario: 过滤态重排清除过滤

- **WHEN** 队列浮层过滤生效时用户触发 `queue.shuffle`
- **THEN** 过滤被清除且完整队列按新顺序显示

#### Scenario: 空或单项队列无操作

- **WHEN** 队列为空或只有 1 首曲目时用户触发 `queue.shuffle`
- **THEN** 队列不变且不显示提示

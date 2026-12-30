# playback-queue Specification

## Purpose
定义临时播放队列的入队、消费顺序、面板操作与生命周期，让用户在不破坏当前播放列表的情况下临时插入想听的曲目。

## Requirements

### Requirement: 入队操作

选中曲目时，触发 `queue.insert_next` SHALL 将其插入当前曲目之后；触发 `queue.append` SHALL 追加到队尾；已存在于队列中的曲目再次入队 SHALL 被忽略。

#### Scenario: 下一首播放

- **WHEN** 用户选中曲目并触发 `queue.insert_next`
- **THEN** 该曲目成为队列首项
- **AND** 下一次切歌时首先播放它

#### Scenario: 重复入队

- **WHEN** 曲目已在队列中且用户再次触发 `queue.insert_next` 或 `queue.append`
- **THEN** 队列保持不变并提示已在队列中

### Requirement: 队列消费顺序

自然播完或触发 `playback.next` 时，若队列非空，SHALL 先播放队首并从队列移除；队列为空时 SHALL 按当前播放模式继续。消费导致队列缩短后，队列浮层光标 SHALL 被夹紧到当前队列范围，不出现越界光标或无高亮行。

#### Scenario: 队列优先

- **WHEN** 当前曲目结束且队列非空
- **THEN** 播放队首曲目
- **AND** 该曲目从队列移除

#### Scenario: 队列耗尽

- **WHEN** 当前曲目结束且队列为空
- **THEN** 按当前播放模式选择下一首

#### Scenario: 消费后光标夹紧

- **WHEN** 队列浮层光标位于末项且队列消费移除队首曲目
- **THEN** 光标夹紧到缩短后的队列末项
- **AND** 浮层始终高亮一个有效队列项

### Requirement: 队列面板

触发 `queue.open` SHALL 打开队列面板，显示顺序与当前位置；支持逐行移动、首尾跳转、按可见高度翻页、移除选中项、移动选中项、播放选中项与清空；触发 `queue.close` SHALL 关闭面板。重新打开队列面板 SHALL 夹紧光标到当前队列范围并保持选中项可见，SHALL NOT 重置已选中的队列项。

#### Scenario: 移除队列项

- **WHEN** 队列面板打开且用户触发 `queue.remove`
- **THEN** 选中项从队列移除，光标保持有效

#### Scenario: 清空队列

- **WHEN** 用户触发 `queue.clear`
- **THEN** 队列清空，当前播放不受影响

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

### Requirement: 队列持久化与恢复

队列 SHALL 在切歌、切换 Tab、打开浮层时保留；退出应用时 SHALL 把剩余队列项保存到本地存储，下次启动时恢复并跳过已不在曲库中的曲目（保持原顺序与去重）；启动恢复 SHALL NOT 自动播放队列项，也不改变上次会话曲目；手动从曲库选曲 SHALL NOT 清空队列。

#### Scenario: 跨曲目保留

- **WHEN** 队列非空时用户手动播放另一首曲目
- **THEN** 队列内容保持不变

#### Scenario: 退出后恢复队列

- **WHEN** 用户向队列加入若干曲目后退出并重新启动应用
- **THEN** 队列按退出时的顺序恢复这些曲目
- **AND** 当前播放曲目与播放状态按既有会话恢复规则处理，不因恢复队列而自动播放

#### Scenario: 恢复时跳过缺失曲目

- **WHEN** 队列中包含已从曲库删除的曲目，用户退出后重新启动应用
- **THEN** 恢复后的队列只包含仍存在于曲库的曲目
- **AND** 剩余曲目顺序保持不变

#### Scenario: 空队列退出

- **WHEN** 用户清空队列后退出并重新启动应用
- **THEN** 队列为空

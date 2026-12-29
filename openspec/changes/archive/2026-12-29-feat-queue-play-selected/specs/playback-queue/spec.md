## MODIFIED Requirements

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

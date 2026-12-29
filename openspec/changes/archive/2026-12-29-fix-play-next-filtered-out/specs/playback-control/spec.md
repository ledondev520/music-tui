## MODIFIED Requirements

### Requirement: 上一曲与下一曲

触发 `playback.next` SHALL 按当前播放模式选择下一首；触发 `playback.prev` SHALL 忽略随机模式按线性顺序返回上一首，首项之前回绕到末项。手动跳转 SHALL NOT 改变播放队列内容。当前曲目不在过滤列表中或尚未播放时，下一首 SHALL 从列表首项继续（单曲模式重复首项），随机模式 SHALL 从洗牌序列首项开始。

#### Scenario: 非随机模式上一曲

- **WHEN** 模式为顺序且当前曲目为列表第二项时触发 `playback.prev`
- **THEN** 播放列表第一项

#### Scenario: 首项回绕

- **WHEN** 当前曲目为列表第一项时触发 `playback.prev`
- **THEN** 播放列表最后一项

#### Scenario: 当前曲目被过滤隐藏时下一首

- **WHEN** 当前曲目不在过滤列表中且用户触发 `playback.next`
- **THEN** 顺序、循环与单曲模式播放过滤列表首项
- **AND** 单曲列表不会被判定为播放结束

#### Scenario: 随机模式当前曲目不在洗牌序列中

- **WHEN** 随机模式下当前曲目不在洗牌序列中且用户触发 `playback.next`
- **THEN** 从洗牌序列首项开始寻找可播放曲目

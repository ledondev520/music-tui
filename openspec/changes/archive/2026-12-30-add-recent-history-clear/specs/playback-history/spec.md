## ADDED Requirements

### Requirement: 清空播放历史

最近播放浮层 SHALL 支持触发 `replay.clear` 清空全部播放历史记录；清空后浮层保持打开并显示本地化空态，状态栏显示本地化瞬态提示；清空 SHALL NOT 影响当前播放、播放队列或歌单内容。空历史时浮层 footer SHALL 只保留关闭提示，非空时 SHALL 包含播放选中、清空与关闭提示。清空后再次成功播放曲目 SHALL 重新写入历史。

#### Scenario: 清空历史

- **WHEN** 最近播放浮层打开且历史非空，用户触发 `replay.clear`
- **THEN** 播放历史被清空
- **AND** 浮层保持打开并显示空态文案
- **AND** 状态栏显示清空提示

#### Scenario: 空历史时清空为无操作

- **WHEN** 历史为空时用户触发 `replay.clear`
- **THEN** 不报错且浮层保持空态
- **AND** 不显示多余状态提示

#### Scenario: 清空不影响播放与歌单

- **WHEN** 当前正在播放曲目且用户清空历史
- **THEN** 当前曲目继续播放
- **AND** 播放队列与各歌单内容保持不变

#### Scenario: 清空后重新记录

- **WHEN** 清空历史后用户成功播放曲目 A
- **THEN** 最近播放列表只包含曲目 A

#### Scenario: 空历史 footer 仅关闭

- **WHEN** 最近播放浮层打开且历史为空
- **THEN** footer 只显示关闭提示
- **AND** 不显示播放选中与清空提示

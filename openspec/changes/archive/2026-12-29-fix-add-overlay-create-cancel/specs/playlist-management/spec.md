## MODIFIED Requirements

### Requirement: 从选择浮层新建歌单

「添加到歌单」浮层中触发 `playlist.new` SHALL 进入新建流程，创建后自动把当前曲目加入新歌单；在新建流程输入态取消 SHALL 一次性关闭「添加到歌单」浮层并清除暂存的曲目目标与输入内容，SHALL NOT 停留在歌单选择列表。

#### Scenario: 新建并加入

- **WHEN** 用户在浮层触发 `playlist.new` 并输入名称回车
- **THEN** 新歌单创建
- **AND** 当前曲目被加入该歌单
- **AND** 浮层关闭并显示成功提示

#### Scenario: 取消新建关闭浮层

- **WHEN** 用户在「添加到歌单」浮层进入新建歌单输入态后按 `Esc`
- **THEN** 整个浮层关闭
- **AND** 暂存的新建曲目目标与输入内容被清空

## MODIFIED Requirements

### Requirement: 播放与暂停

触发 `playback.play` SHALL 播放当前选中的曲目；触发 `playback.pause` SHALL 在播放与暂停之间切换；选中曲目播放时 SHALL 自动开始播放；当光标曲目与当前播放曲目相同时，再次触发 `playback.play` SHALL 进入全屏播放器视图；当前播放曲目被搜索过滤或格式偏好隐藏时，`playback.play` SHALL 播放光标选中的曲目，SHALL NOT 因当前曲目不可见而进入全屏。

#### Scenario: 播放选中曲目

- **WHEN** 用户在曲目列表选中曲目并触发 `playback.play`
- **THEN** 播放器加载该曲目并从起点开始播放
- **AND** 状态栏显示当前播放曲目

#### Scenario: 暂停与恢复

- **WHEN** 曲目正在播放时触发 `playback.pause`，再次触发同一动作
- **THEN** 第一次调用后进入暂停状态
- **AND** 第二次调用后从暂停位置继续播放

#### Scenario: 播放失败

- **WHEN** 选中的曲目文件无法解码或打开
- **THEN** 状态栏显示本地化错误
- **AND** 之前正在播放的曲目不受影响

#### Scenario: 播放失败保持当前曲目

- **WHEN** 当前曲目正在播放，用户选择另一首无法打开或解码的曲目
- **THEN** 之前正在播放的曲目继续播放，播放状态与音频流保持不变

#### Scenario: 当前曲目被过滤隐藏时再次播放

- **WHEN** 当前播放曲目被搜索过滤或格式偏好隐藏，光标指向列表中的一首可见曲目且用户触发 `playback.play`
- **THEN** 播放器播放光标选中的曲目
- **AND** 不进入全屏播放器视图

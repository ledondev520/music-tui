## ADDED Requirements

### Requirement: 静音切换

触发 `playback.mute` SHALL 在当前音量大于 0 时保存当前音量并将音量设为 0，再次触发 SHALL 恢复保存的音量；若静音前音量即为 0，恢复 SHALL 使用默认音量 1.0。静音状态 SHALL 反映在播放器音量图标上，且 SHALL NOT 改变播放模式、播放位置或队列。

#### Scenario: 静音并恢复

- **WHEN** 当前音量为 0.8 时触发 `playback.mute`，随后再次触发
- **THEN** 第一次触发后音量为 0，播放器显示静音图标
- **AND** 第二次触发后音量恢复为 0.8

#### Scenario: 从零音量取消静音

- **WHEN** 当前音量为 0 时触发 `playback.mute`
- **THEN** 音量恢复为默认值 1.0

#### Scenario: 静音不影响其他状态

- **WHEN** 播放中触发 `playback.mute`
- **THEN** 当前播放曲目、播放模式与队列保持不变

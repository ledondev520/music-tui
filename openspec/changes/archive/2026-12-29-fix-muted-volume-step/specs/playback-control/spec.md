## MODIFIED Requirements

### Requirement: 音量调节

触发 `playback.volume_up` / `playback.volume_down` SHALL 每次将音量增减 0.1；音量 SHALL 限制在 `[0.0, 2.0]`；默认音量为 1.0。静音状态（音量为 0 且有静音前音量记录）下触发 `playback.volume_up` SHALL 恢复静音前音量并清除该记录；触发 `playback.volume_down` SHALL 保持音量为 0。

#### Scenario: 提升音量

- **WHEN** 音量为 1.0 时触发 `playback.volume_up`
- **THEN** 音量变为 1.1

#### Scenario: 音量上限

- **WHEN** 音量为 2.0 时再次触发 `playback.volume_up`
- **THEN** 音量保持 2.0

#### Scenario: 静音时提升音量

- **WHEN** 音量为 0.8 时触发 `playback.mute` 进入静音，随后触发 `playback.volume_up`
- **THEN** 音量恢复为 0.8 并清除静音前音量记录
- **AND** 再次触发 `playback.volume_up` 时音量变为 0.9

#### Scenario: 静音时降低音量

- **WHEN** 用户处于静音状态并触发 `playback.volume_down`
- **THEN** 音量保持为 0

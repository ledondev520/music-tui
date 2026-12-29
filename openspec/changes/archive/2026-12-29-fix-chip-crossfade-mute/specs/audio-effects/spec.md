## MODIFIED Requirements

### Requirement: 8-bit 模式切换

触发 `playback.chip` SHALL 在当前曲目未处于 8-bit 模式时启动转换：调用外部 `p2chip` 工具将当前曲目转换为芯片音乐版本，转换完成后以固定 1.2 秒淡出原曲、淡入转换版本，并从相同播放位置继续；当前曲目已处于 8-bit 模式时 SHALL 淡入淡出切回原曲。

#### Scenario: 切到 8-bit

- **WHEN** 当前曲目正在播放且未处于 8-bit 模式，用户触发 `playback.chip`
- **THEN** 状态栏显示转换中
- **AND** 转换完成后以淡入淡出切到 8-bit 版本
- **AND** 切换后播放位置与原曲一致

#### Scenario: 切回原曲

- **WHEN** 当前曲目处于 8-bit 模式，用户再次触发 `playback.chip`
- **THEN** 淡入淡出切回原曲
- **AND** 退出 8-bit 模式

#### Scenario: 转换中忽略重复触发

- **WHEN** 转换或淡入淡出进行中，用户再次触发 `playback.chip`
- **THEN** 不启动新的转换也不改变当前播放

#### Scenario: 静音状态下切换 8-bit

- **WHEN** 用户将音量调为 0 后触发 `playback.chip` 或切回原曲并完成淡入淡出
- **THEN** 切换后的音频流保持静音，不得以可听音量播放

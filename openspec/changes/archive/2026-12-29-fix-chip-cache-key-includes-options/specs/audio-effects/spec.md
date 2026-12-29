## MODIFIED Requirements

### Requirement: 8-bit 转换缓存

已转换的 8-bit 文件 SHALL 缓存在临时目录；同一曲目在同一 p2chip 参数下再次触发 `playback.chip` SHALL 直接使用缓存结果而无需重新调用 `p2chip`；不同 p2chip 参数 SHALL 使用不同的缓存文件，不得互相覆盖。

#### Scenario: 命中缓存

- **WHEN** 同一曲目已完成过一次 8-bit 转换并再次触发 `playback.chip`
- **THEN** 不启动新的 `p2chip` 进程
- **AND** 直接开始淡入淡出切换

#### Scenario: 参数变化使用新缓存

- **WHEN** 用户修改 p2chip 选项后再次触发同一曲目的 `playback.chip`
- **THEN** 使用新参数重新转换
- **AND** 输出文件与旧参数产物不同，不覆盖旧文件

#### Scenario: 临时文件清理

- **WHEN** 应用退出
- **THEN** 临时转换目录被删除

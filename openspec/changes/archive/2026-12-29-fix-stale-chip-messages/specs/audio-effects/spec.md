## MODIFIED Requirements

### Requirement: 切歌时延续 8-bit 模式

处于 8-bit 模式时切换曲目，新曲目 SHALL 自动触发 8-bit 转换。

#### Scenario: 下一首自动转换

- **WHEN** 当前曲目处于 8-bit 模式且播放切换到下一首
- **THEN** 新曲目自动开始 8-bit 转换

#### Scenario: 忽略旧曲目的在途转换结果

- **WHEN** 8-bit 转换或淡入淡出进行中用户切换曲目，随后旧曲目的转换/淡入淡出完成消息到达
- **THEN** 旧结果被忽略，不改变新曲目的 8-bit 状态与缓存路径
- **AND** 旧曲目的失败消息不覆盖状态栏

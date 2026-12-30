## ADDED Requirements

### Requirement: 歌词偏移常驻徽标

当正在播放的曲目存在同步歌词且其持久化歌词偏移不为 0 时，状态栏 SHALL 在既有状态/模式/队列 chip 之后常驻显示偏移徽标（带符号的秒值，如 `+0.5s`、`-1.5s`）；偏移为 0、无当前曲目、纯文本歌词或无歌词时 SHALL NOT 显示徽标。徽标 SHALL 计入状态栏宽度预算，窄终端下状态栏总宽度 SHALL NOT 超出终端宽度；Ascii（无色）配置下徽标 SHALL 输出纯文本。调整偏移使偏移变为 0 时徽标 SHALL 立即消失，调整为非 0 时 SHALL 立即出现。

#### Scenario: 非零偏移显示徽标

- **WHEN** 当前曲目为同步歌词且偏移为 +1.5 秒
- **THEN** 状态栏显示 `+1.5s` 徽标

#### Scenario: 零偏移不显示

- **WHEN** 当前曲目偏移为 0
- **THEN** 状态栏不显示偏移徽标

#### Scenario: 调整后即时更新

- **WHEN** 用户通过 `lyrics.offset_earlier` 把偏移从 0 调整为 -0.5 秒，再通过 `lyrics.offset_later` 调整回 0
- **THEN** 第一次调整后状态栏出现 `-0.5s` 徽标
- **AND** 回到 0 后徽标消失

#### Scenario: 窄终端不溢出

- **WHEN** 偏移徽标存在且终端宽度较窄
- **THEN** 状态栏可见宽度不超过终端宽度

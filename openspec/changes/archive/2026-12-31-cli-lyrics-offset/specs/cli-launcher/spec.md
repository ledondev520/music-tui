## ADDED Requirements

### Requirement: 歌词偏移命令行

命令行 SHALL 支持 `--lyrics-offset <曲目路径>` 配合 `--offset-ms <毫秒>`：按路径查找曲库曲目并写入（覆盖）其歌词偏移，范围夹紧到 ±30000 毫秒，打印 `Set lyrics offset for <标题> to <带符号秒数>s`；找不到曲目时输出错误并以 1 退出。命令行 SHALL 支持 `--clear-lyrics-offsets` 删除全部以 `lyrics_offset.` 开头的设置并打印 `Cleared N lyrics offsets`。两模式互斥并与其他一次性模式互斥（退出 2）；缺少配对的 `--offset-ms` 或毫秒值非整数时退出 2。

#### Scenario: 设置曲目偏移

- **WHEN** 曲库中存在路径 `/m/a.mp3` 且用户运行 `--lyrics-offset /m/a.mp3 --offset-ms 1500`
- **THEN** 该曲目的 `lyrics_offset.<id>` 设置为 `1500` 并输出 `Set lyrics offset for Alpha to +1.5s`

#### Scenario: 负偏移与夹紧

- **WHEN** 用户运行 `--lyrics-offset /m/a.mp3 --offset-ms -90000`
- **THEN** 保存的偏移为 `-30000`

#### Scenario: 找不到曲目

- **WHEN** 给定路径不在曲库中
- **THEN** 命令输出可读错误并以 1 退出且不写入任何设置

#### Scenario: 清除全部偏移

- **WHEN** 数据库中存在 2 条歌词偏移设置且用户运行 `--clear-lyrics-offsets`
- **THEN** 两条设置被删除并输出 `Cleared 2 lyrics offsets`
- **AND** 其他设置保持不变

#### Scenario: 参数错误

- **WHEN** 用户只传 `--lyrics-offset` 未配对 `--offset-ms`，或 `--offset-ms` 不是整数
- **THEN** 命令以 2 退出并输出可读错误

## ADDED Requirements

### Requirement: 按歌单设置歌词偏移命令行

命令行 SHALL 支持 `--lyrics-offset-playlist <名称>` 配合 `--offset-ms <毫秒>`：为指定歌单（收藏歌单不区分大小写）全部曲库曲目写入夹紧到 ±30000 的歌词偏移，打印 `Set lyrics offset for N tracks to <带符号秒数>s`，`--dry-run` 打印 `Would set ...` 且不写入。缺少 `--offset-ms`、与 `--lyrics-offset` 或 `--lyrics-offset-search` 混用、名称为空或与其他一次性模式混用时退出 2。

#### Scenario: 按歌单设置偏移

- **WHEN** 歌单 Road 含 2 首曲目且用户运行 `--lyrics-offset-playlist Road --offset-ms 500`
- **THEN** 两首曲目都保存 `500` 并输出 `Set lyrics offset for 2 tracks to +0.5s`

#### Scenario: 按歌单参数校验

- **WHEN** 用户只传 `--lyrics-offset-playlist Road` 未配对 `--offset-ms`，或同时传入 `--lyrics-offset` 与 `--lyrics-offset-playlist`
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 批量移除歌词偏移命令行

命令行 SHALL 支持可重复的 `--remove-lyrics-offset-search <查询>` 与 `--remove-lyrics-offset-playlist <名称>`（可组合，结果取并集）。对匹配曲库曲目中已存在 `lyrics_offset.<id>` 设置者删除该设置且不改动其他偏移，打印 `Removed N lyrics offsets`，`--dry-run` 打印 `Would remove N lyrics offsets`。查询或名称为空、与其他一次性模式混用时退出 2。

#### Scenario: 按查询移除偏移

- **WHEN** 曲库中 2 首 Jazz 曲目已保存歌词偏移、另 1 首 Rock 曲目也保存了偏移，用户运行 `--remove-lyrics-offset-search g:Jazz`
- **THEN** 仅两首 Jazz 曲目的偏移被删除并输出 `Removed 2 lyrics offsets`
- **AND** Rock 曲目的偏移保持不变

#### Scenario: 并集去重

- **WHEN** 用户同时给出 `--remove-lyrics-offset-playlist Road` 与 `--remove-lyrics-offset-search t:Alpha`，其中 Alpha 属于 Road 且已保存偏移
- **THEN** 只删除 1 条偏移并输出 `Removed 1 lyrics offsets`

#### Scenario: 空查询校验

- **WHEN** 用户传入 `--remove-lyrics-offset-search` 且查询为空
- **THEN** 命令以 2 退出并输出可读错误

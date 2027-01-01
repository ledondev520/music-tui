## ADDED Requirements

### Requirement: 按查询设置歌词偏移命令行

命令行 SHALL 支持一次性模式 `--lyrics-offset-search <查询>` 配合 `--offset-ms <毫秒>`：按共享搜索语义匹配曲库曲目并把偏移（夹紧到 ±30000 毫秒）保存到每个匹配曲目，打印 `Set lyrics offset for <N> tracks to <±秒>`；`--dry-run` 只打印 `Would set lyrics offset for <N> tracks to <±秒>` 且不写库；缺少 `--offset-ms`、查询为空或与 `--lyrics-offset` 及其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询批量设置偏移

- **WHEN** 曲库中 2 首爵士曲目匹配查询 `g:Jazz`，用户运行 `--lyrics-offset-search g:Jazz --offset-ms 500`
- **THEN** 这 2 首曲目的歌词偏移保存为 500 且输出 `Set lyrics offset for 2 tracks to +0.5s`

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--lyrics-offset-search g:Jazz --offset-ms -250 --dry-run`
- **THEN** 输出 `Would set lyrics offset for <N> tracks to -0.3s`（按毫秒四舍五入格式）且不写库
- **WHEN** 用户运行 `--lyrics-offset-search g:Jazz`（缺少 `--offset-ms`）或 `--lyrics-offset-search g:Jazz --offset-ms 0 --lyrics-offset /m/a.mp3`
- **THEN** 退出 2 并向标准错误输出可读错误

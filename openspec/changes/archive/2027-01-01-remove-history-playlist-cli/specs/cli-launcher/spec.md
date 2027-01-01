## ADDED Requirements

### Requirement: 按歌单移除历史统计与播放日志命令行

命令行 SHALL 支持可重复的 `--remove-history-playlist <名称>`、`--remove-stats-playlist <名称>` 与 `--remove-play-log-playlist <名称>`（收藏歌单不区分大小写），与既有路径 / 查询选择器合并取并集去重：分别移除该歌单曲目在最近播放历史、累计播放统计与追加播放日志中的记录，保留其他曲目数据，输出既有摘要（`Removed N history entries` / `Removed N play stats` / `Removed N play-log entries`，`--dry-run` 输出 `Would ...` 预览且不写入）。未知歌单输出错误并以 1 退出；歌单名为空或与其他一次性模式混用时退出 2。

#### Scenario: 按歌单移除播放统计

- **WHEN** 歌单 Road 含 2 首有播放次数的曲目，另 1 首无关曲目也有统计，用户运行 `--remove-stats-playlist Road`
- **THEN** 仅 Road 的 2 首曲目统计被移除并输出 `Removed 2 play stats`
- **AND** 无关曲目统计保持不变

#### Scenario: 与查询选择器合并去重

- **WHEN** 用户同时给出 `--remove-history-playlist Road` 与 `--remove-history-search t:Alpha`，其中 Alpha 属于 Road
- **THEN** Alpha 只计数一次

#### Scenario: 未知歌单与空名称

- **WHEN** 用户运行 `--remove-play-log-playlist Missing` 或 `--remove-play-log-playlist "  "`
- **THEN** 未知歌单以 1 退出，空名称以 2 退出

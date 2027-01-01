## ADDED Requirements

### Requirement: 播放日志重置

清空播放日志 SHALL 删除全部追加播放日志行；之后 `--listening-stats` 与收听统计浮层 SHALL 显示空统计（总播放次数 0、最繁忙日期为空、无每日行与前 5 首曲目），而最近播放历史、累计播放统计（`track_stats`）、曲库、歌单与设置 SHALL 保持不变。

#### Scenario: 清空后收听统计为空

- **WHEN** 用户先播放两首曲目再运行 `--clear-play-log`
- **THEN** 收听统计浮层与 `--listening-stats-json` 的总播放次数为 0 且无每日统计
- **AND** 最近播放浮层仍显示这两首曲目

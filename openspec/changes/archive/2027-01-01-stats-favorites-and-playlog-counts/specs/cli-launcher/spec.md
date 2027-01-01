## ADDED Requirements

### Requirement: 统计输出包含收藏数与播放日志条数

`--stats` 文本输出 SHALL 在播放历史条数之后包含 `Favorites: <N>` 与 `Play log entries: <N>` 两行；`--stats-json` SHALL 在既有字段之外包含整数字段 `favorites` 与 `play_log_entries`。`favorites` SHALL 为内置收藏歌单中的有效曲目数（无收藏时为 0），`play_log_entries` SHALL 为追加播放日志的总行数（`--clear-play-log` 后为 0）。其余既有输出字段与顺序 SHALL 保持不变。

#### Scenario: 文本统计包含新计数

- **WHEN** 曲库有 2 首曲目、其中 1 首已收藏且播放日志有 3 条记录，用户运行 `music-tui --stats`
- **THEN** 输出含 `Favorites: 1` 与 `Play log entries: 3`，位于 `Play history entries:` 之后

#### Scenario: JSON 统计包含新字段

- **WHEN** 同上状态用户运行 `music-tui --stats-json`
- **THEN** JSON 的 `favorites` 为 1、`play_log_entries` 为 3，且既有字段值不变

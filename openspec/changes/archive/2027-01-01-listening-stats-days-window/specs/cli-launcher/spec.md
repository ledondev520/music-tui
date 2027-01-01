## ADDED Requirements

### Requirement: 收听统计时间窗口

命令行 SHALL 支持修饰旗标 `--listening-stats-days <N>`：`N` 必须为正整数且只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出）。窗口生效时 SHALL 只统计 UTC 日期在 `N-1` 天前当日零点至今日（今日计为第 1 天）之间的播放日志行，时间戳为零的行不计入；该窗口 SHALL 同时作用于文本统计、JSON 统计与 `--listening-stats-export` 导出，并与 `--query` 叠加。`N` 为 1 时只统计今日 UTC 的播放。

#### Scenario: 仅今日播放

- **WHEN** 播放日志含今日 UTC 2 次播放与 3 天前 1 次播放，用户运行 `music-tui --listening-stats --listening-stats-days 1`
- **THEN** 输出 `Total plays: 2`，不含 3 天前的播放

#### Scenario: 窗口叠加导出与查询

- **WHEN** 用户运行 `music-tui --listening-stats --listening-stats-days 7 --listening-stats-export /tmp/week.m3u`
- **THEN** 导出只包含最近 7 天内播放过的曲目
- **WHEN** 追加 `--query s:bill`
- **THEN** 统计与导出都只包含窗口内且匹配 Bill 的播放

#### Scenario: 非法参数

- **WHEN** 用户单独传入 `--listening-stats-days 7`、传入 `--listening-stats-days 0` 或非数字值
- **THEN** 以退出码 2 退出并在标准错误说明原因

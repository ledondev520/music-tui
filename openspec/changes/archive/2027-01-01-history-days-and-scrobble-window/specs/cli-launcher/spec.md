## ADDED Requirements

### Requirement: 历史记录时间窗口

命令行 SHALL 支持修饰旗标 `--days <N>`：`N` 必须为正整数且只能与 `--history`、`--history-json`、`--scrobble-export` 或 `--scrobble-export-json` 一起使用（否则以退出码 2 退出）。窗口生效时这些模式 SHALL 只保留播放时间在最近 `N` 个 UTC 日内的历史条目（今日计为第 1 天，时间戳为零的条目排除），并在窗口结果之上再应用 `--query`、`--sort-by`、`--limit` 与 `--export-out` M3U 导出。

#### Scenario: 仅今日的历史记录

- **WHEN** 最近播放历史含今日 UTC 1 次播放与 10 天前 1 次播放，用户运行 `music-tui --history --days 1`
- **THEN** 输出只包含今日那条记录，最后一行打印 `1 history entries`
- **WHEN** 用户运行 `music-tui --history-json --days 7`
- **THEN** JSON 数组只包含窗口内的条目

#### Scenario: 爬虫导出窗口

- **WHEN** 用户运行 `music-tui --scrobble-export --days 7`
- **THEN** 只输出最近 7 天内的播放行并以对应条数结尾
- **WHEN** 用户运行 `music-tui --scrobble-export-json --days 7 --query s:bill`
- **THEN** 只输出窗口内且匹配 Bill 的条目

#### Scenario: 非法参数

- **WHEN** 用户单独传入 `--days 7`、传入 `--days 0` 或与 `--stats` 同用
- **THEN** 以退出码 2 退出并在标准错误说明原因

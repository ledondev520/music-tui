## ADDED Requirements

### Requirement: 最近播放 JSON 输出

命令行 SHALL 支持 `--history-json`：打开本地数据库后按 `--history` 相同顺序（最新在前）输出 JSON 数组（空历史为 `[]`），每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）与 `played_at`（UTC RFC3339，未知为 `null`）。艺术家取清空控制字符后的艺术家，为空回退专辑艺术家。该模式与其他一次性模式（含 `--history`、`--export-out`）互斥，冲突以退出码 2 退出；SHALL NOT 启动 TUI、初始化音频或修改数据；读取失败输出可读错误并退出非 0。

#### Scenario: 输出最近播放 JSON

- **WHEN** 播放历史含艺术家 X 的曲目 Alpha（路径 `/m/a.mp3`，时长 60 秒，MP3，播放时间 2026-01-02T03:04:05Z），用户运行 `music-tui --history-json`
- **THEN** 输出可解析的 JSON 数组，首项 `id` 为 `a`、`artist` 为 `X`、`title` 为 `Alpha`、`path` 为 `/m/a.mp3`、`duration_ms` 为 60000、`format` 为 `MP3`、`played_at` 为 `2026-01-02T03:04:05Z`

#### Scenario: 空历史与未知时间

- **WHEN** 没有播放历史时运行 `--history-json`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 历史条目播放时间未知
- **THEN** 该项 `played_at` 为 `null`

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--history-json` 与 `--history` 或 `--stats`，或 `--history-json --export-out /tmp/x.m3u`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 最常播放 JSON 输出

命令行 SHALL 支持 `--top-played-json`：打开本地数据库后按 `--top-played` 相同顺序（播放次数降序）输出 JSON 数组（无统计为 `[]`），每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）、`play_count` 与 `last_played_at`（UTC RFC3339 或 `null`）。艺术家取清空控制字符后的艺术家，为空回退专辑艺术家。该模式与其他一次性模式（含 `--top-played`、`--export-out`）互斥，冲突以退出码 2 退出；SHALL NOT 启动 TUI、初始化音频或修改数据；读取失败输出可读错误并退出非 0。

#### Scenario: 输出最常播放 JSON

- **WHEN** 曲目 a（艺术家 X）播放 5 次、曲目 c（无艺术家、专辑艺术家 Comp Artist）播放 2 次且用户运行 `music-tui --top-played-json`
- **THEN** 输出可解析的 JSON 数组，首项 `id` 为 `a`、`play_count` 为 5，次项 `id` 为 `c`、`play_count` 为 2
- **AND** 次项 `artist` 为 `Comp Artist`

#### Scenario: 无统计与未知时间

- **WHEN** 没有播放统计时运行 `--top-played-json`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 统计条目最近播放时间未知
- **THEN** 该项 `last_played_at` 为 `null`

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--top-played-json` 与 `--top-played`、`--history-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

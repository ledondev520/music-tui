## ADDED Requirements

### Requirement: 队列查看文本命令行

命令行 SHALL 支持 `--queue-tracks`：打开本地数据库后按持久化队列顺序为每首仍在曲库中的曲目打印一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空回退专辑艺术家，清除控制字符），缺失曲目跳过，最后打印 `<N> tracks`（N 为实际打印的曲目数）；空队列只打印 `0 tracks`。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与数据；与本文件中的其他一次性模式互斥，冲突时以退出码 2 退出并输出可读错误；读取失败时向标准错误输出可读错误并以 1 退出。

#### Scenario: 列出队列曲目

- **WHEN** 持久化队列为 a、b 且曲库含曲目 a（艺术家 X，标题 Alpha，路径 `/m/a.mp3`）与 b（艺术家 Y），用户运行 `music-tui --queue-tracks`
- **THEN** 标准输出依次打印 `X<TAB>Alpha<TAB>/m/a.mp3`、`Y<TAB>…<TAB>/m/b.mp3` 与 `2 tracks`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 缺失曲目跳过与空队列

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库）
- **THEN** 只打印 a 与 b 两行且末行为 `2 tracks`
- **WHEN** 队列为空
- **THEN** 只打印 `0 tracks` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-tracks` 与 `--export-queue /tmp/q.m3u` 或 `--queue /m/a.mp3`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列查看 JSON 命令行

命令行 SHALL 支持 `--queue-json`：打开本地数据库后按持久化队列顺序输出 JSON 数组（空队列为 `[]`）。曲库中存在的条目含 `id`、`artist`（清除控制字符、为空回退专辑艺术家）、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）与 `missing` 为 `false`；已不在曲库的队列 ID SHALL 保留为只含 `id` 与 `missing` 为 `true` 的对象（其余字段省略）。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与数据；与本文件中的其他一次性模式互斥，冲突时以退出码 2 退出并输出可读错误；读取失败时向标准错误输出可读错误并以 1 退出。

#### Scenario: 输出队列 JSON

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库），a 为艺术家 X 的 Alpha 曲目，用户运行 `music-tui --queue-json`
- **THEN** 输出可解析的 JSON 数组，共 3 项
- **AND** 首项 `id` 为 `a`、`artist` 为 `X`、`missing` 为 `false`
- **AND** 次项只有 `id` 为 `ghost` 与 `missing` 为 `true`（`title`、`artist`、`path` 等字段省略）
- **AND** 末项 `id` 为 `b`

#### Scenario: 空队列 JSON

- **WHEN** 持久化队列为空
- **THEN** 输出 `[]` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-json` 与 `--queue-tracks` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

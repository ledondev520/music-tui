## ADDED Requirements

### Requirement: 歌词偏移列表排序截断命令行

命令行 SHALL 允许 `--list-lyrics-offsets` 与 `--list-lyrics-offsets-json` 配合 `--limit <N>` 与 `--sort-by <字段>`：字段 SHALL 为 `path`（默认：有路径的条目按路径升序、孤儿键在后）、`offset`（偏移毫秒升序，相同则按路径 / track ID）或 `id`（track ID 升序）；排序后文本模式先跳过孤儿键再截断、JSON 模式直接截断为前 N 条，文本摘要 `<N> lyrics offsets` 与 JSON 数组长度为截断后的数量。未知字段、非正整数 `--limit` 或与分析 / 写入等不支持的模式配对 SHALL 以 2 退出并输出可读错误，且不得修改持久化数据。

#### Scenario: 按偏移排序并截断

- **WHEN** 已保存三个歌词偏移（Alpha +1.5s、Beta -0.5s、Gamma +3.0s），用户运行 `--list-lyrics-offsets --sort-by offset --limit 2`
- **THEN** 依次输出 Beta（-0.5s）、Alpha（+1.5s）两行并以 `2 lyrics offsets` 结尾且退出 0
- **WHEN** 用户运行 `--list-lyrics-offsets-json --sort-by id`
- **THEN** JSON 数组按 track_id 升序排列全部条目

#### Scenario: 默认排序与 limit

- **WHEN** 用户运行 `--list-lyrics-offsets --limit 1`
- **THEN** 输出按路径排序后的第一条并打印 `1 lyrics offsets`

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-lyrics-offsets --sort-by nope`、`--list-lyrics-offsets-json --limit 0` 或 `--list-lyrics-offsets --sort-by offset --stats`
- **THEN** 以 2 退出并输出可读错误

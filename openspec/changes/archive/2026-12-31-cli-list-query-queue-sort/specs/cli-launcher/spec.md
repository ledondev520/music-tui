## ADDED Requirements

### Requirement: 列表与队列查询排序命令行

命令行 SHALL 允许 `--list-tracks`（含 `--export-out` 导出）、`--list-tracks-json` 配合 `--query <查询>`（按 `--search` 语义过滤后再 `--sort-by` 排序并按 `--limit` 截断，摘要计数为截断后数量），并允许 `--queue-tracks`、`--queue-json` 配合 `--query <查询>` 与 `--sort-by <字段>`：查询只保留仍在曲库且匹配的条目（JSON 不含 `missing` 条目），排序按共享字段把库内条目重排到原索引、缺失条目保持原位，`--limit` 截断最终输出。非法字段、空白查询或不支持的配对 SHALL 以 2 退出且不修改数据。

#### Scenario: 整库列表过滤排序

- **WHEN** 曲库含 X/Alpha、Y/Beta、Comp Artist/Gamma，用户运行 `--list-tracks --query "s:y" --sort-by title` 或 `--list-tracks-json --query "a" --sort-by title --limit 1`
- **THEN** 只输出匹配曲目（JSON 为截断后的 1 项），摘要计数与 JSON 数组为过滤排序截断后的数量并退出 0
- **WHEN** 用户运行 `--list-tracks --query "t:alp" --export-out /tmp/one.m3u`
- **THEN** `/tmp/one.m3u` 只含 Alpha 并打印 `Exported 1 tracks to /tmp/one.m3u`

#### Scenario: 队列列表过滤与排序

- **WHEN** 持久化队列含仍在曲库的 Beta、Alpha 与一个缺失 ID，用户运行 `--queue-tracks --query "s:y"` 或 `--queue-json --query "a"`
- **THEN** 只输出仍在曲库且匹配的条目，JSON 不含缺失条目并退出 0
- **WHEN** 用户运行 `--queue-tracks --sort-by title` 或 `--queue-json --sort-by title --limit 2`
- **THEN** 仍在曲库的条目按标题重排、缺失条目保持原索引位置，输出顺序与 `--sort-queue --sort-by title` 写回后的顺序一致并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-tracks --query " "`、`--queue-tracks --sort-by nope` 或 `--queue-json --query x --stats`
- **THEN** 以 2 退出并输出可读错误

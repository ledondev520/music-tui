## ADDED Requirements

### Requirement: 整单入队与队列导出查询命令行

命令行 SHALL 允许 `--queue-playlist <名称>` 与 `--queue-playlist-next <名称>` 配合 `--query <查询>`：只把歌单中按 `--search` 语义匹配查询的曲目按歌单顺序追加到队尾或插入队头，跳过已排队的 ID；`--dry-run` SHALL 打印 `Would queue N tracks from <名称>`（N 为实际会新增的条数）。`--export-queue <路径>` SHALL 接受 `--query <查询>`，只把持久化队列中仍在曲库且匹配查询的曲目写出（可再配合 `--sort-by` / `--limit` / `--absolute`），摘要为实际写出条数。空白查询、与不支持的模式配对或歌单不存在 SHALL 输出可读错误并以 1 或 2 退出。

#### Scenario: 按查询整单入队

- **WHEN** 歌单 Road 含 Beta、Alpha、Gamma，用户运行 `--queue-playlist Road --query "s:X" --dry-run` 或 `--queue-playlist-next Road --query "t:alp"`
- **THEN** 试运行打印 `Would queue 1 tracks from Road` 且队列不变；真实执行只把 Alpha 插到队头并打印 `Queued 1 tracks from Road`

#### Scenario: 按查询导出队列

- **WHEN** 持久化队列含 Alpha、Beta、Gamma，用户运行 `--export-queue /tmp/q.m3u --query "s:X"` 或 `--export-queue /tmp/q.m3u --query "a" --sort-by title --limit 1`
- **THEN** 导出文件只含匹配的曲目并打印 `Exported N tracks to /tmp/q.m3u`

#### Scenario: 参数错误

- **WHEN** 用户运行 `--queue-playlist Road --query " "`、`--export-queue /tmp/q.m3u --query " "` 或 `--export-queue /tmp/q.m3u --query x --stats`
- **THEN** 以 2 退出并输出可读错误

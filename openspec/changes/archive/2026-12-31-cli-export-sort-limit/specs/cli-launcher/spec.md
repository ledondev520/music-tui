## ADDED Requirements

### Requirement: 导出排序与截断命令行

命令行 SHALL 允许 `--export-playlist <名称>`（含 `--export-out`、`--query`、`--absolute`）配合 `--sort-by <字段>` 与 `--limit <N>`：先按查询过滤歌单曲目，再按共享曲库排序语义排序，最后截断为前 N 首，并把结果写成 M3U，打印 `Exported N tracks to <路径>`（N 为截断后条数）。`--export-queue <路径>` SHALL 同样接受 `--sort-by <字段>` 与 `--limit <N>`：排序只重排仍在曲库的条目并保持缺失条目槽位（与 `--sort-queue` 一致），M3U 只写出仍在曲库的条目，截断作用于写出条数。未知 `--sort-by` 字段、非正整数 `--limit` 或不支持的配对 SHALL 以 2 退出并输出可读错误。

#### Scenario: 歌单导出排序截断

- **WHEN** 歌单 Road 含按歌单顺序排列的 Gamma、Beta、Alpha，用户运行 `--export-playlist Road --export-out /tmp/top.m3u --sort-by title --limit 2`
- **THEN** `/tmp/top.m3u` 依次包含 Alpha、Beta 两首并打印 `Exported 2 tracks to /tmp/top.m3u` 且退出 0
- **WHEN** 用户运行 `--export-playlist Road --query "t:alp" --sort-by title --limit 1`
- **THEN** 导出文件只含 Alpha 并打印 `Exported 1 tracks to <路径>`

#### Scenario: 队列导出排序截断

- **WHEN** 持久化队列含 Alpha、缺失 ID、Beta，用户运行 `--export-queue /tmp/q.m3u --sort-by title` 或 `--export-queue /tmp/q.m3u --sort-by title --limit 1`
- **THEN** 未截断时文件含 Alpha、Beta 两首（缺失 ID 不写出）；截断时只含 Alpha 并打印 `Exported 1 tracks to /tmp/q.m3u`

#### Scenario: 参数错误

- **WHEN** 用户运行 `--export-queue /tmp/q.m3u --sort-by nope`、`--export-playlist Road --limit 0` 或 `--export-playlist Road --sort-by title --stats`
- **THEN** 以 2 退出并输出可读错误

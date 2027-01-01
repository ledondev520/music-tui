## ADDED Requirements

### Requirement: 相同内容导出跳过写入

利用 `--export-out` 或路径旗标写出 M3U / CSV 的单文件导出模式在目标文件已存在且内容与本次将要写出的字节完全相同时 SHALL 跳过写入并把标准输出摘要改为 `Unchanged <路径> (<N> tracks)`；内容不同或文件不存在时 SHALL 照常写入并打印 `Exported <N> tracks to <路径>`；`--dry-run` 仍只打印 `Would export <N> tracks to <路径>`。该判定 SHALL 覆盖 `--export-playlist`、`--playlist-tracks`、`--list-tracks`、`--search`、`--history`、`--top-played`、`--missing-files`、`--export-queue` 与 `--list-favorites` 的 `--export-out` 导出。

#### Scenario: 重复导出同内容

- **WHEN** 用户两次运行 `--export-playlist Road --export-out /tmp/road.m3u` 且期间无变化
- **THEN** 第二次输出 `Unchanged /tmp/road.m3u (2 tracks)` 且文件修改时间不变

#### Scenario: 内容变化后重新写入

- **WHEN** 曲库变化后再次导出到同一路径
- **THEN** 输出 `Exported 3 tracks to /tmp/road.m3u` 并覆盖文件

## ADDED Requirements

### Requirement: M3U 导出试运行

命令行 SHALL 允许 `--dry-run` 配合 M3U 导出模式 `--export-playlist`、`--search --export-out`、`--list-tracks --export-out`、`--history --export-out`、`--top-played --export-out`、`--export-queue` 与 `--export-all-playlists`：提供该旗标时 SHALL NOT 创建或覆盖任何文件，按与真实导出相同的解析、过滤、排序与 `--limit` 截断结果向标准输出打印 `Would export N tracks to <路径>`（`--export-all-playlists` 打印 `Would export N playlists to <目录>`）并退出 0。运行期校验错误（如歌单不存在）仍以 1 退出并输出可读错误；`--dry-run` 单独出现或与不受支持的模式同用仍以退出码 2 退出。

#### Scenario: 歌单导出的试运行

- **WHEN** 歌单 Road 含 3 首曲目，用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u --limit 2 --dry-run`
- **THEN** 打印 `Would export 2 tracks to /tmp/road.m3u` 且不创建文件

#### Scenario: 队列与批量导出的试运行

- **WHEN** 队列含 2 首可解析曲目，用户运行 `--export-queue /tmp/q.m3u --dry-run`
- **THEN** 打印 `Would export 2 tracks to /tmp/q.m3u` 且不创建文件
- **WHEN** 存在 2 个歌单时运行 `--export-all-playlists --export-dir /tmp/out --dry-run`
- **THEN** 打印 `Would export 2 playlists to /tmp/out` 且目录中不新增文件

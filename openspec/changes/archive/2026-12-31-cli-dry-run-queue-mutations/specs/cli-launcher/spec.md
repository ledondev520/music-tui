## ADDED Requirements

### Requirement: 队列入队扩展试运行

命令行 SHALL 允许 `--dry-run` 与 `--queue`、`--import-queue`、`--search-queue` 配合：预览不写入持久化队列，打印 `Would queue N tracks`（N 为跳过已排队 ID 后实际会追加的数量）并以 0 退出。`--queue` 路径无效或 M3U 不可读时仍以 1 退出并输出可读错误；`--dry-run` 与读模式（如 `--search`、`--queue-tracks`）同用仍以 2 退出。

#### Scenario: 预览队列入队

- **WHEN** 队列为 a 且用户运行 `music-tui --queue /m/a.mp3 --queue /m/b.mp3 --dry-run`
- **THEN** 打印 `Would queue 1 tracks` 并以 0 退出，队列仍为 a

#### Scenario: 预览导入与搜索入队

- **WHEN** 用户运行 `--import-queue q.m3u --dry-run` 或 `--search-queue "s:X" --dry-run`
- **THEN** 打印 `Would queue N tracks` 且队列不变

#### Scenario: 错误保留

- **WHEN** 用户运行 `--queue /m/missing.mp3 --dry-run` 或 `--search x --dry-run`
- **THEN** 分别以 1（未知路径）或 2（读模式不支持试运行）退出并输出可读错误

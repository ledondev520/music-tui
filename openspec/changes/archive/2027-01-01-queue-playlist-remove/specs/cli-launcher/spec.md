## ADDED Requirements

### Requirement: 按歌单从队列移除

命令行 SHALL 支持可重复的一次性模式 `--queue-remove-playlist <歌单名>`：打开持久化队列后移除该歌单全部曲目对应的队列条目（按曲库曲目 ID 匹配，歌单内重复曲目只计一次），打印 `Removed <N> tracks from the queue`；`--dry-run` SHALL 只打印 `Would remove <N> tracks from the queue` 且不写库；与 `--queue-remove <路径>` 同时给出时两类移除合并去重并输出一次摘要；未知歌单 SHALL 向标准错误输出可读错误并退出 1；名称为空或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 移除歌单对应队列条目

- **WHEN** 队列为 a、b、c，歌单 Road 含曲目 b 与 c，用户运行 `--queue-remove-playlist Road`
- **THEN** 输出 `Removed 2 tracks from the queue` 且队列只剩 a

#### Scenario: 组合与未知歌单

- **WHEN** 用户运行 `--queue-remove-playlist Missing`
- **THEN** 退出 1 并输出可读错误
- **WHEN** 用户运行 `--queue-remove-playlist Road --queue-remove a --dry-run`
- **THEN** 输出 `Would remove 3 tracks from the queue` 且队列不变

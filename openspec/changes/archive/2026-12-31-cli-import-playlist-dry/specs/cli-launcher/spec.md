## ADDED Requirements

### Requirement: 歌单与队列写操作试运行

命令行 SHALL 支持 `--dry-run` 配合 `--delete-playlist <名称>`、`--queue-remove <路径>…`、`--queue-prune`、`--playlist-add <名称> --track <路径>…` 与 `--playlist-remove <名称> --track <路径>…` 使用。提供该旗标时 SHALL NOT 修改歌单、队列或任何持久化数据，只打印与真实执行同口径的预览摘要并退出 0。

#### Scenario: 删除歌单试运行

- **WHEN** 歌单 Road 含 2 首曲目，用户运行 `music-tui --delete-playlist Road --dry-run`
- **THEN** 打印 `Would delete playlist Road with 2 tracks` 并退出 0
- **AND** 歌单 Road 仍存在

#### Scenario: 歌单增删试运行

- **WHEN** 用户运行 `music-tui --playlist-add Road --track /m/a.mp3 --track /m/missing.mp3 --dry-run`
- **THEN** 打印 `Would add 1 tracks to Road` 并退出 0
- **AND** 歌单 Road 曲目数不变

#### Scenario: 队列清理试运行

- **WHEN** 队列含 2 个悬空 ID，用户运行 `music-tui --queue-prune --dry-run`
- **THEN** 打印 `Would remove 2 missing tracks from the queue` 并退出 0
- **AND** 队列内容不变

### Requirement: 写操作试运行摘要与校验

提供 `--dry-run` 时，标准输出 SHALL 打印与真实执行相同计数口径的预览摘要之一：`Would delete playlist <名称> with N tracks`、`Would remove N tracks from the queue`、`Would remove N missing tracks from the queue`、`Would add N tracks to <名称>`、`Would remove N tracks from <名称>`。运行期校验（歌单不存在、目录或数据库错误、参数空白等）SHALL 与不带 `--dry-run` 时相同并以相同非 0 退出码退出；`--dry-run` 单独出现或与不受支持的模式同用时 SHALL 以退出码 2 退出并输出可读错误。

#### Scenario: 摘要文案与口径

- **WHEN** 队列含 2 个悬空 ID，用户运行 `music-tui --queue-prune --dry-run`
- **THEN** 打印 `Would remove 2 missing tracks from the queue` 并退出 0
- **WHEN** 歌单 Road 含 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `--queue-remove /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 1 tracks from the queue` 并退出 0

#### Scenario: 校验与非法组合

- **WHEN** 歌单 Missing 不存在时运行 `music-tui --delete-playlist Missing --dry-run`
- **THEN** 向标准错误输出可读错误并以 1 退出
- **WHEN** 用户运行 `--dry-run` 单独出现或与 `--stats` 同用
- **THEN** 以 2 退出并输出可读错误

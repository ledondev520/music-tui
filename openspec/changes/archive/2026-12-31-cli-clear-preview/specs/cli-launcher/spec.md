## ADDED Requirements

### Requirement: 清理类命令行试运行

命令行 SHALL 支持 `--dry-run` 修饰旗标，仅可配合 `--clear-queue`、`--clear-history`、`--clear-stats`、`--clear-lyrics-offsets`、`--clear-lyrics-cache` 或 `--unset-setting` 使用。提供该旗标时 SHALL NOT 修改任何持久化数据或删除缓存文件，只向标准输出打印与真实清理相同计数口径的预览摘要：`Would clear N queued tracks`、`Would clear N history entries`、`Would clear N play stats`、`Would clear N lyrics offsets`、`Would clear N lyrics cache entries`、`Would remove N settings`，并退出 0。`--dry-run` 单独出现或与上述六种之外的任何一次性模式同用时 SHALL 作为参数错误以退出码 2 退出并输出可读错误。

#### Scenario: 试运行不修改数据

- **WHEN** 已保存队列含 2 个 ID，用户运行 `music-tui --clear-queue --dry-run`
- **THEN** 打印 `Would clear 2 queued tracks` 并退出 0
- **AND** 再次运行 `music-tui --queue-tracks` 仍显示原队列

#### Scenario: 设置项试运行只统计存在的键

- **WHEN** 设置含 `volume` 与 `language`，用户运行 `music-tui --unset-setting volume missing volume --dry-run`
- **THEN** 打印 `Would remove 1 settings` 并退出 0
- **AND** `volume` 设置仍存在

#### Scenario: 未搭配清理模式

- **WHEN** 用户单独运行 `music-tui --dry-run`，或运行 `music-tui --stats --dry-run`
- **THEN** 以 2 退出并输出可读错误

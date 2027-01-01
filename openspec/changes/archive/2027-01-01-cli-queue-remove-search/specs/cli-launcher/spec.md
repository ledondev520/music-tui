## ADDED Requirements

### Requirement: 按查询从队列移除

命令行 SHALL 支持可重复的一次性模式 `--queue-remove-search <查询>`：按与 `--search-queue` 及 TUI 相同的共享搜索语义（字段前缀、引号短语、`-` 排除词项）匹配曲库曲目，并移除持久化队列中命中曲目的全部条目（多条查询取并集，队列中已不在曲库的条目不受影响），打印 `Removed <N> tracks from the queue`；`--dry-run` SHALL 只打印 `Would remove <N> tracks from the queue` 且不写库；SHALL 可与 `--queue-remove <路径>` 及 `--queue-remove-playlist <歌单名>` 任意组合为同一次移除（去重并输出一次摘要）；查询为空或仅空白、或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询移除队列条目

- **WHEN** 队列含 Alpha、Beta、Alpha (Live)，用户运行 `--queue-remove-search live`
- **THEN** 输出 `Removed 1 tracks from the queue` 且队列只剩 Alpha、Beta

#### Scenario: 查询组合字段前缀与排除词项

- **WHEN** 用户运行 `--queue-remove-search "miles -live"` 或 `--queue-remove-search "-f:mp3"`
- **THEN** 仅队列中命中该共享搜索语义的曲目条目被移除

#### Scenario: 与其他移除模式合并与预演

- **WHEN** 用户运行 `--queue-remove-search jazz --queue-remove <Alpha 路径> --dry-run`
- **THEN** 输出合并去重后的 `Would remove <N> tracks from the queue` 且队列不变

#### Scenario: 非法输入

- **WHEN** 用户运行 `--queue-remove-search "   "` 或与 `--stats` 组合
- **THEN** 退出 2 并向标准错误输出可读错误

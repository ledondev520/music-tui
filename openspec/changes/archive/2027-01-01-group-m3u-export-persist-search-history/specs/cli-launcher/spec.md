## ADDED Requirements

### Requirement: 清除搜索历史命令行

命令行 SHALL 支持一次性模式 `--clear-search-history`：打开本地数据库后按共享的搜索历史解析规则统计 `search_history` 设置中的条目数，删除该设置键并打印 `Cleared N search history entries` 并退出 0；`--dry-run` SHALL 打印 `Would clear N search history entries` 且不修改数据库。其他设置、曲库、播放历史与统计 SHALL NOT 受影响；设置缺失或值非法时 N 为 0。该模式与其他一次性模式互斥（退出 2）；帮助输出 SHALL 列出该选项。

#### Scenario: 清除搜索历史

- **WHEN** 设置中含有 `search_history`（2 条查询），用户运行 `music-tui --clear-search-history`
- **THEN** 打印 `Cleared 2 search history entries` 并退出 0
- **AND** `search_history` 设置被删除，其他设置保留

#### Scenario: 试运行与参数错误

- **WHEN** 用户运行 `music-tui --clear-search-history --dry-run`
- **THEN** 打印 `Would clear 2 search history entries` 且设置保持不变
- **WHEN** 用户同时传入 `--clear-search-history` 与 `--stats`，或设置缺失时运行
- **THEN** 前者以 2 退出并输出可读错误，后者打印 `Cleared 0 search history entries` 并退出 0

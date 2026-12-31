## ADDED Requirements

### Requirement: 清理缺失文件曲目命令行

命令行 SHALL 支持一次性模式 `--prune-missing`：打开本地数据库后删除曲库中文件已不存在（`os.Stat` 失败或路径为空）的曲目，并沿用曲库同步的剪枝规则清理这些曲目在歌单、播放历史、累计统计与歌词偏移中的引用；打印 `Removed N missing tracks` 并退出 0（无缺失时 N 为 0 且数据库不变）。配合 `--dry-run` 时 SHALL NOT 修改数据库，只打印 `Would remove N missing tracks` 并退出 0。该模式与本规范中的其他一次性模式互斥（退出码 2 并输出可读错误）；数据库读写失败时输出可读错误并以 1 退出。帮助输出 SHALL 列出该选项。

#### Scenario: 清理缺失曲目

- **WHEN** 曲库含文件存在的曲目与文件已删除的曲目，用户运行 `music-tui --prune-missing`
- **THEN** 缺失曲目从曲库、歌单引用、播放历史、累计统计与歌词偏移中移除，现存曲目保留，打印 `Removed 1 missing tracks` 并退出 0

#### Scenario: 试运行与无缺失

- **WHEN** 用户运行 `music-tui --prune-missing --dry-run`
- **THEN** 打印 `Would remove N missing tracks` 并退出 0，曲库与歌单均未改变
- **WHEN** 曲库中所有文件均存在
- **THEN** 打印 `Removed 0 missing tracks` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--prune-missing` 与 `--stats` 或 `--missing-files`
- **THEN** 以 2 退出并输出可读错误

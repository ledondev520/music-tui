## ADDED Requirements

### Requirement: 收听统计常听曲风导出

命令行 SHALL 提供 `--listening-stats-export-genres <路径>`，仅可与 `--listening-stats` 或 `--listening-stats-json` 同用：把常听曲风排行中各曲风的已播放曲目按曲风排行顺序（同一曲风内按播放次数降序、标题升序、ID 升序）写出为 M3U（`--csv` 为 CSV），遵守 `--query`、`--listening-stats-days`、`--absolute` 与 `--dry-run`（只打印 `Would export N tracks to <路径>`），成功打印 `Exported N tracks to <路径>`；单独使用、空路径、与任一其他 `--listening-stats-export*` 同用 SHALL 以退出码 2 报错。曲风分组口径 SHALL 与 `--listening-stats` 的 `Top genre` 行一致（清理后曲风名，大小写不敏感合并，空曲风排除）。

#### Scenario: 导出常听曲风曲目为 M3U

- **WHEN** 播放日志含 Jazz 两首已播放曲目与 Rock 一首，用户运行 `--listening-stats --listening-stats-export-genres /tmp/genres.m3u`
- **THEN** 文件按曲风排行顺序列出已播放曲目并打印 `Exported 3 tracks to /tmp/genres.m3u`

#### Scenario: 冲突模式拒绝

- **WHEN** 用户单独使用 `--listening-stats-export-genres`，或与 `--listening-stats-export-albums` 同用
- **THEN** 命令以退出码 2 失败并输出错误说明

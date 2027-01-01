## ADDED Requirements

### Requirement: 收听统计常听专辑导出

命令行 SHALL 提供 `--listening-stats-export-albums <路径>`，仅可与 `--listening-stats` 或 `--listening-stats-json` 同用：把常听专辑排行中各专辑的已播放曲目按专辑排行顺序（同一专辑内按播放次数降序、标题升序、ID 升序）写出为 M3U（`--csv` 为 CSV），遵守 `--query`、`--listening-stats-days`、`--absolute` 与 `--dry-run`（只打印 `Would export N tracks to <路径>`），成功打印 `Exported N tracks to <路径>`；单独使用、空路径、与 `--listening-stats-export` 或 `--listening-stats-export-artists` 同用 SHALL 以退出码 2 报错。专辑分组口径 SHALL 与 `--listening-stats` 的 `Top album` 行一致（清理后专辑名与艺术家组合，大小写不敏感）。

#### Scenario: 导出常听专辑曲目为 M3U

- **WHEN** 播放日志含 Miles/Kind 两张已播放曲目与 Bill/Portrait 一张，用户运行 `--listening-stats --listening-stats-export-albums /tmp/albums.m3u`
- **THEN** 文件按专辑排行顺序列出已播放曲目并打印 `Exported 3 tracks to /tmp/albums.m3u`

#### Scenario: 冲突模式拒绝

- **WHEN** 用户单独使用 `--listening-stats-export-albums`，或与 `--listening-stats-export-artists` 同用
- **THEN** 命令以退出码 2 失败并输出错误说明

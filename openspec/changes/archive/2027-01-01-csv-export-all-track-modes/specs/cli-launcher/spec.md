## ADDED Requirements

### Requirement: 全导出模式 CSV 输出

修饰旗标 `--csv` SHALL 适用于所有曲目列表导出模式（`--list-tracks` / `--search` / `--history` / `--top-played` 配合 `--export-out`，`--export-queue`，`--export-all-playlists`，以及 `--listening-stats-export`、`--duplicate-report-m3u`、`--play-log-m3u` 路径旗标）。使用 `--csv` 时导出文件 SHALL 采用与歌单 CSV 相同的表头与 RFC 4180 转义规则，stdout 摘要行保持不变；`--export-all-playlists` SHALL 写出 `<名称>.csv`。未提供导出目标或与 `--absolute` 同用时 SHALL 以退出码 2 退出。

#### Scenario: 曲库与历史 CSV

- **WHEN** 用户运行 `music-tui --list-tracks --export-out /tmp/lib.csv --csv`
- **THEN** 输出 `Exported N tracks to /tmp/lib.csv`，文件以 CSV 表头开始且每首曲目一行
- **WHEN** 用户运行 `music-tui --history --export-out /tmp/h.csv --csv --limit 2`
- **THEN** 文件含表头与 2 行记录

#### Scenario: 统计与日志路径旗标 CSV

- **WHEN** 用户运行 `music-tui --listening-stats --listening-stats-export /tmp/s.csv --csv`
- **THEN** 写出 CSV 文件并打印 `Exported N tracks to /tmp/s.csv`
- **WHEN** 用户运行 `music-tui --play-log --play-log-m3u /tmp/p.csv --csv`
- **THEN** 写出 CSV 文件（重复播放各占一行）

#### Scenario: 批量歌单 CSV 与非法组合

- **WHEN** 用户运行 `music-tui --export-all-playlists --csv --export-dir /tmp/out`
- **THEN** 每个歌单写出 `.csv` 文件而非 `.m3u`
- **WHEN** 用户单独传入 `--csv` 或同时传入 `--csv --absolute` 与导出目标
- **THEN** 以退出码 2 退出并输出可读错误

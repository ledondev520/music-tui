## ADDED Requirements

### Requirement: 收听统计常听艺术家导出命令行

命令行 SHALL 支持修饰旗标 `--listening-stats-export-artists <路径>`，只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出），且 SHALL NOT 与 `--listening-stats-export` 同时提供（否则以退出码 2 退出）。触发时 SHALL 把常听艺术家排行中各艺术家的已播放曲目按艺术家排行顺序（同一艺术家内按播放次数降序、标题升序、ID 升序）写出为 M3U 文件，遵守 `--query`、`--listening-stats-days`、`--absolute` 与 `--csv`，并打印 `Exported N tracks to <路径>`；配合 `--dry-run` 只打印 `Would export N tracks to <路径>` 而不写文件；无排行时写出仅含 `#EXTM3U` 头的文件并退出 0。

#### Scenario: 导出常听艺术家曲目

- **WHEN** 播放日志中 Miles 的曲目播放 2 次、Bill 的曲目播放 1 次，用户运行 `music-tui --listening-stats --listening-stats-export-artists /tmp/artists.m3u`
- **THEN** 输出 `Exported 2 tracks to /tmp/artists.m3u`，文件按 Miles 的曲目在前、Bill 的曲目在后

#### Scenario: 预览与互斥

- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 2 tracks to /tmp/artists.m3u` 且不创建文件
- **WHEN** 用户同时传入 `--listening-stats-export` 与 `--listening-stats-export-artists`，或只传入 `--listening-stats-export-artists /tmp/a.m3u`
- **THEN** 以退出码 2 退出并在标准错误输出可读错误

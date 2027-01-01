## ADDED Requirements

### Requirement: 重复曲目报告全部成员 M3U 导出

命令行 SHALL 支持修饰旗标 `--duplicate-report-m3u-all <路径>`，只能与 `--duplicate-report` 或 `--duplicate-report-json` 一起使用且 SHALL NOT 与 `--duplicate-report-m3u` 同时提供（否则以退出码 2 退出）：把当前报告的重复组（遵守 `--query` 与 `--limit`）的每个成员按显示顺序与组内原有顺序写出为 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`、`--csv` 与 `--dry-run`（只打印 `Would export N tracks to <路径>` 而不写文件）；无重复组时写出仅含 `#EXTM3U` 头的文件。

#### Scenario: 导出全部重复成员

- **WHEN** 报告的重复组含 2 组共 4 首曲目，用户运行 `music-tui --duplicate-report --duplicate-report-m3u-all /tmp/all.m3u`
- **THEN** 输出 `Exported 4 tracks to /tmp/all.m3u`，文件包含全部 4 首曲目

#### Scenario: 预览与互斥

- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 4 tracks to /tmp/all.m3u` 且不创建文件
- **WHEN** 用户同时传入 `--duplicate-report-m3u` 与 `--duplicate-report-m3u-all`，或只传入 `--duplicate-report-m3u-all /tmp/all.m3u`
- **THEN** 以退出码 2 退出并在标准错误输出可读错误

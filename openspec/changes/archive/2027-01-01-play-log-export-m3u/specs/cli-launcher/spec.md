## ADDED Requirements

### Requirement: 播放日志 M3U 导出

命令行 SHALL 支持修饰旗标 `--play-log-m3u <路径>`，只能与 `--play-log` 或 `--play-log-json` 一起使用（否则或以空路径传入时以退出码 2 退出）：把 `--play-log` 列出的记录（遵守 `--days`、`--query` 与 `--limit`，按新到旧顺序，重复播放的曲目重复出现）写出为扩展 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`；配合 `--dry-run` 只打印 `Would export N tracks to <路径>` 而不写文件。无记录时写出仅含 `#EXTM3U` 头的文件并打印 `Exported 0 tracks to <路径>`。

#### Scenario: 按播放顺序导出

- **WHEN** 播放日志记录曲目 A 播放 2 次、曲目 B 播放 1 次（B 最新），用户运行 `music-tui --play-log --play-log-m3u /tmp/log.m3u`
- **THEN** 输出 `Exported 3 tracks to /tmp/log.m3u`，文件按 B、A、A 顺序包含三条条目

#### Scenario: 预览、过滤与非法使用

- **WHEN** 用户追加 `--dry-run`
- **THEN** 输出 `Would export 3 tracks to /tmp/log.m3u` 且不创建文件
- **WHEN** 用户追加 `--limit 1`
- **THEN** 只导出最近一条记录
- **WHEN** 用户单独传入 `--play-log-m3u /tmp/log.m3u`
- **THEN** 以退出码 2 退出并在标准错误说明需要 `--play-log` 或 `--play-log-json`

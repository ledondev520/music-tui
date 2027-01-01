## ADDED Requirements

### Requirement: 收听统计 M3U 导出

命令行 SHALL 支持修饰旗标 `--listening-stats-export <路径>`，只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出）：把播放日志中仍有曲库记录的曲目（`--query` 生效时只含匹配曲目）按播放次数降序、标题升序、ID 升序写出为 M3U 文件并打印 `Exported N tracks to <路径>`；配合 `--dry-run` SHALL 只打印 `Would export N tracks to <路径>` 而不写文件。该模式 SHALL NOT 与其它一次性模式互斥计数冲突，但 `--listening-stats-export` 单独出现 SHALL 报错。

#### Scenario: 导出收听曲目

- **WHEN** 播放日志记录曲目 A 播放 2 次、曲目 B 播放 1 次，用户运行 `music-tui --listening-stats --listening-stats-export /tmp/listen.m3u`
- **THEN** 输出 `Exported 2 tracks to /tmp/listen.m3u`，文件按 A、B 顺序包含两首曲目

#### Scenario: 预览与单独使用

- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 2 tracks to /tmp/listen.m3u` 且不创建文件
- **WHEN** 只传入 `--listening-stats-export /tmp/listen.m3u`
- **THEN** 以退出码 2 退出并在标准错误说明需要 `--listening-stats` 或 `--listening-stats-json`

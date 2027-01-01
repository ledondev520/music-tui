## ADDED Requirements

### Requirement: 重复曲目报告最佳版本 M3U 导出

命令行 SHALL 支持修饰旗标 `--duplicate-report-m3u <路径>`，只能与 `--duplicate-report` 或 `--duplicate-report-json` 一起使用（否则以退出码 2 退出，空路径同样报错）：把报告中的每个重复组（遵守 `--query` 与 `--limit`）的最佳格式成员按报告顺序写出为扩展 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`；配合 `--dry-run` 时只打印 `Would export N tracks to <路径>` 而不写文件。无重复组时写出仅含 `#EXTM3U` 头的文件并打印 `Exported 0 tracks to <路径>`。

#### Scenario: 导出最佳版本

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本，用户运行 `music-tui --duplicate-report --duplicate-report-m3u /tmp/best.m3u`
- **THEN** 输出 `Exported 1 tracks to /tmp/best.m3u`，文件只包含 FLAC 版本的路径
- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 1 tracks to /tmp/best.m3u` 且不创建文件

#### Scenario: 过滤与非法使用

- **WHEN** 用户追加 `--query` 只匹配其中一组
- **THEN** 导出只包含匹配组的最佳成员
- **WHEN** 用户单独传入 `--duplicate-report-m3u /tmp/best.m3u`
- **THEN** 以退出码 2 退出并在标准错误说明需要 `--duplicate-report` 或 `--duplicate-report-json`

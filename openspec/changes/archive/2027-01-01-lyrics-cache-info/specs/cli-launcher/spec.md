## ADDED Requirements

### Requirement: 在线歌词缓存信息命令行

命令行 SHALL 支持只读一次性模式 `--lyrics-cache-info`：统计在线歌词缓存目录中的缓存条目数与普通文件总大小，并打印 `Lyrics cache: <N> files, <大小>`（大小使用与 `--cover-cache-info` 相同的人类可读格式，空缓存为 `0 B`）；缓存目录不存在时视为空缓存并退出 0；与 `--dry-run` 或其它一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 打印缓存条目数与大小

- **WHEN** 在线歌词缓存目录含 2 个缓存文件共 2 字节，用户运行 `--lyrics-cache-info`
- **THEN** 输出 `Lyrics cache: 2 files, 2 B` 并退出 0

#### Scenario: 空缓存与非法组合

- **WHEN** 缓存目录为空，用户运行 `--lyrics-cache-info`
- **THEN** 输出 `Lyrics cache: 0 files, 0 B`
- **WHEN** 用户运行 `--lyrics-cache-info --dry-run` 或 `--lyrics-cache-info --stats`
- **THEN** 退出 2 并向标准错误输出可读错误

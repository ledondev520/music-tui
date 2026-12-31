## ADDED Requirements

### Requirement: 封面缓存查看命令行

命令行 SHALL 支持 `--cover-cache-info`：打开本地数据库后检查封面缓存目录（`~/.cache/music-tui/covers/`，遵循 `XDG_CACHE_HOME`），向标准输出打印 `Cover cache: N files, X`（N 为目录下普通文件数量，X 为这些文件大小合计的可读表示，单位 B / KB / MB / GB，如 `1.5 KB`），空或缺失目录打印 `Cover cache: 0 files, 0 B`，退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 统计封面缓存

- **WHEN** 封面缓存目录含 2 个文件（各 1 字节），用户运行 `music-tui --cover-cache-info`
- **THEN** 打印 `Cover cache: 2 files, 2 B` 并退出 0

#### Scenario: 空缓存与冲突

- **WHEN** 封面缓存目录为空或不存在时运行 `--cover-cache-info`
- **THEN** 打印 `Cover cache: 0 files, 0 B` 并退出 0
- **WHEN** 同时传入 `--cover-cache-info` 与 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 清理封面缓存命令行

命令行 SHALL 支持 `--clear-cover-cache`：删除封面缓存目录下的全部普通文件（保留子目录），向标准输出打印 `Cleared N cover cache entries`（N 为删除文件数），退出 0；配合 `--dry-run` 时 SHALL NOT 删除任何文件，只打印 `Would clear N cover cache entries` 并退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 清理封面缓存

- **WHEN** 封面缓存目录含 3 个文件与 1 个子目录，用户运行 `music-tui --clear-cover-cache`
- **THEN** 3 个文件被删除、子目录保留，打印 `Cleared 3 cover cache entries` 并退出 0

#### Scenario: 试运行预览

- **WHEN** 封面缓存目录含 2 个文件，用户运行 `music-tui --clear-cover-cache --dry-run`
- **THEN** 打印 `Would clear 2 cover cache entries` 并退出 0
- **AND** 两个文件仍然存在

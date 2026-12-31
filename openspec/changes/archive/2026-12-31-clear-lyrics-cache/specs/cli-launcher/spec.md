## ADDED Requirements

### Requirement: 清除在线歌词缓存命令行

命令行 SHALL 支持 `--clear-lyrics-cache`：打开本地数据库后删除在线歌词缓存目录（`store.LyricsCacheDir()`，遵循 `XDG_CACHE_HOME`，默认 `~/.cache/music-tui/lyrics/`）中的全部缓存条目（`*.json` 文件与残留的 `.cache-*.tmp` 临时文件），向标准输出打印 `Cleared N lyrics cache entries`（N 为删除的 `*.json` 缓存条目数）后退出 0；目录为空或不存在时 N 为 0 并仍打印摘要。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单、队列、播放历史与歌词偏移设置；与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；删除失败时向标准错误输出可读错误并以 1 退出。帮助输出 SHALL 列出该选项。

#### Scenario: 清理歌词缓存

- **WHEN** 缓存目录含 2 个 `*.json` 缓存条目与 1 个 `.cache-abc.tmp` 临时文件，用户运行 `music-tui --clear-lyrics-cache`
- **THEN** 这些文件全部被删除，标准输出打印 `Cleared 2 lyrics cache entries` 并退出 0

#### Scenario: 空缓存目录

- **WHEN** 缓存目录为空或不存在
- **THEN** 标准输出打印 `Cleared 0 lyrics cache entries` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--clear-lyrics-cache` 与 `--clear-lyrics-offsets` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

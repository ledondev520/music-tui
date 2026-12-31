## ADDED Requirements

### Requirement: 歌单反转命令行

命令行 SHALL 支持 `--reverse-playlist <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），把该歌单中仍在曲库的曲目顺序反转并以连续位置持久化，打印 `Reversed N tracks in <名称>` 并退出 0（N 为反向前的曲库内曲目数；空歌单或仅 1 首时顺序不变但仍打印摘要）。支持 `--dry-run`，只打印 `Would reverse N tracks in <名称>` 且不改动顺序。歌单不存在时 SHALL 以 1 退出并输出可读错误；空白名称或与其他一次性模式同用 SHALL 以 2 退出；不得启动 TUI、初始化音频或改动播放队列、历史与统计。帮助输出 SHALL 列出该选项。

#### Scenario: 反转歌单

- **WHEN** 歌单 Road 含 a、b、c 且用户运行 `music-tui --reverse-playlist Road`
- **THEN** 歌单顺序变为 c、b、a 并打印 `Reversed 3 tracks in Road` 且退出 0

#### Scenario: 干跑

- **WHEN** 用户运行 `music-tui --reverse-playlist Road --dry-run`
- **THEN** 打印 `Would reverse 3 tracks in Road` 且歌单顺序保持 a、b、c

#### Scenario: 参数错误与缺失歌单

- **WHEN** 歌单 Missing 不存在时运行 `--reverse-playlist Missing`，或传入 `--reverse-playlist ""`，或同时传入 `--reverse-playlist Road` 与 `--stats`
- **THEN** 缺失歌单以 1 退出，其余情况以 2 退出，且均输出可读错误

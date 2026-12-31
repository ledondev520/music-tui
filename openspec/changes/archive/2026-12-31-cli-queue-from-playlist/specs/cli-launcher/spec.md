## ADDED Requirements

### Requirement: 歌单入队命令行

命令行 SHALL 支持 `--queue-playlist <名称>` 与 `--queue-playlist-next <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写），把歌单曲目按歌单顺序加入持久化播放队列并跳过已在队列中的 ID；`--queue-playlist` 追加到队尾，`--queue-playlist-next` 把新入队曲目按歌单顺序插入队头（其余已有条目顺延）。两者向标准输出打印 `Queued N tracks from <名称>`（N 为新入队条数，收藏显示为 `Favorites`）并退出 0，不启动 TUI、不初始化音频、不修改歌单。名称为空白或与其他一次性模式同时提供时 SHALL 以退出码 2 退出；歌单不存在或数据库读写失败时 SHALL 输出可读错误并以 1 退出。

#### Scenario: 追加歌单到队尾

- **WHEN** 歌单 Road 含 a、b 且队列已有 c，用户运行 `music-tui --queue-playlist Road`
- **THEN** 队列变为 c、a、b 并打印 `Queued 2 tracks from Road`
- **WHEN** 再次运行同一命令
- **THEN** 打印 `Queued 0 tracks from Road` 且队列不变

#### Scenario: 歌单插入队头

- **WHEN** 歌单 Road 含 a、b 且队列已有 [c, a]，用户运行 `--queue-playlist-next Road`
- **THEN** 队列变为 b、c、a 并打印 `Queued 1 tracks from Road`

#### Scenario: 收藏与错误

- **WHEN** 收藏集合含 a 且用户运行 `--queue-playlist FAVORITES`
- **THEN** a 加入队列并打印 `Queued 1 tracks from Favorites`
- **WHEN** 歌单 Missing 不存在
- **THEN** 标准错误输出可读错误并以 1 退出

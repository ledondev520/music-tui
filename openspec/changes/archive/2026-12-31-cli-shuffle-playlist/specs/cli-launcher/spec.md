## ADDED Requirements

### Requirement: 歌单随机重排命令行

命令行 SHALL 支持 `--shuffle-playlist <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），用与 TUI 随机重排相同的语义（Fisher-Yates，仅曲库仍存在的曲目，位置连续持久化）重排并持久化，向标准输出打印 `Shuffled N tracks in <名称>` 后退出 0；空歌单或仅一首曲目的歌单为无操作但仍打印摘要。名称为空白、与其他一次性模式同时提供 SHALL 以退出码 2 退出并输出可读错误；歌单不存在或读写失败时 SHALL 向标准错误输出可读错误并以 1 退出且不修改歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 随机重排歌单

- **WHEN** 歌单 Road 含 4 首曲目，用户运行 `music-tui --shuffle-playlist Road`
- **THEN** 标准输出打印 `Shuffled 4 tracks in Road` 并退出 0
- **AND** 歌单曲目集合不变且位置为连续的 0..3

#### Scenario: 空歌单与单曲歌单

- **WHEN** 歌单为空或仅有 1 首曲目时运行 `--shuffle-playlist Road`
- **THEN** 歌单顺序不变
- **AND** 分别打印 `Shuffled 0 tracks in Road` / `Shuffled 1 tracks in Road` 并退出 0

#### Scenario: 不存在歌单与参数错误

- **WHEN** 歌单不存在时运行 `--shuffle-playlist Missing`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 名称为空或同时传入 `--list-playlists`、`--sort-playlist Road --sort-by title` 等其他模式
- **THEN** 以 2 退出并输出可读错误

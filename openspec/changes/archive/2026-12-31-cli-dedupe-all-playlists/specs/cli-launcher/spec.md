## ADDED Requirements

### Requirement: 全部歌单去重命令行

命令行 SHALL 支持 `--dedupe-all-playlists`：打开本地数据库后对每个歌单（按 `--list-playlists` 顺序，包含内置收藏歌单）使用与 `--dedupe-playlist` 相同的语义去重（小写艺术家、专辑与标题三元组相同视为重复，保留最高音质，音质相同保留首次出现），逐个歌单向标准输出打印 `Deduplicated <名称>: removed N tracks`，最后打印 `Deduplicated M playlists: removed K tracks`（M 为处理歌单数、K 为移除曲目总数）后退出 0；无重复时各歌单 N 为 0 且不改写歌单。与其他一次性模式（含 `--dedupe-playlist`）互斥，冲突以退出码 2 退出；读写数据库失败时向标准错误输出可读错误并以 1 退出。

#### Scenario: 批量去重多个歌单

- **WHEN** 歌单 Road 含同一歌曲的 MP3 与 FLAC 两个版本（标题、艺术家、专辑相同），歌单 Chill 无重复，且内置收藏歌单存在且为空
- **THEN** 标准输出依次打印收藏歌单、Road 与 Chill 各自的 `Deduplicated <名称>: removed N tracks` 行（Road 为 1，其余为 0）
- **AND** 最后一行打印 `Deduplicated 3 playlists: removed 1 tracks`
- **AND** Road 中保留 FLAC 版本且退出码为 0

#### Scenario: 无重复歌单不改写

- **WHEN** 所有歌单都没有重复歌曲
- **THEN** 每个歌单打印 `removed 0 tracks` 并打印汇总行，歌单顺序与内容不变

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--dedupe-all-playlists` 与 `--dedupe-playlist Road` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

## ADDED Requirements

### Requirement: 歌单去重命令行

命令行 SHALL 支持 `--dedupe-playlist <名称>`：按名称查找歌单（`favorites` 不区分大小写），以规范化的小写 艺术家/专辑/标题 作为歌曲身份，每个身份只保留音质最高的一条（同音质保留先出现者），其余移除并写回歌单，打印 `Deduplicated <名称>: removed N tracks`；没有重复时打印 removed 0 且不改动歌单。空白名称或与其他一次性模式同时提供 SHALL 以退出码 2 退出；歌单不存在 SHALL 以 1 退出并输出可读错误。

#### Scenario: 同一歌曲的 MP3 与 FLAC 版本去重

- **WHEN** 歌单依次包含同一歌曲的 MP3 版本、FLAC 版本与另一首歌曲，且用户运行 `--dedupe-playlist Road`
- **THEN** FLAC 版本与另一首歌曲被保留并按原顺序写回
- **AND** 输出 `Deduplicated Road: removed 1 tracks`

#### Scenario: 同音质保留先出现者

- **WHEN** 歌单包含同一歌曲的两条 FLAC 版本
- **THEN** 保留先出现的那一条

#### Scenario: 无重复歌单

- **WHEN** 歌单中每首歌曲身份都不同且用户运行该模式
- **THEN** 输出 `removed 0 tracks` 且歌单顺序不变

#### Scenario: favorites 名称

- **WHEN** 收藏歌单含同一歌曲的多个版本且用户运行 `--dedupe-playlist favorites`
- **THEN** 收藏歌单去重并输出 `Deduplicated Favorites: removed N tracks`

#### Scenario: 参数错误与歌单缺失

- **WHEN** 名称为空或同时传入其他一次性模式
- **THEN** 以 2 退出并输出可读错误
- **WHEN** 名称不存在
- **THEN** 以 1 退出并输出可读错误

## ADDED Requirements

### Requirement: 歌单比较命令行

命令行 SHALL 支持 `--playlist-diff <源歌单>` 配合 `--against-playlist <另一歌单>`，按两个歌单仍在曲库的曲目 ID 集合比较（`favorites` 不区分大小写）。默认按源歌单顺序输出仅源歌单独有的曲目行 `艺术家<TAB>标题<TAB>路径`（艺术家为空回退专辑艺术家）并打印 `<N> tracks in <源歌单> only`；`--common` 输出共有曲目（源顺序）并打印 `<N> common tracks`；`--only-in-target` 按另一歌单顺序输出仅其独有的曲目并打印 `<N> tracks in <另一歌单> only`。均退出 0 且不修改歌单。参数错误或与其他一次性模式同时提供时以退出码 2 退出；歌单不存在时以 1 退出。

#### Scenario: 源歌单独有曲目

- **WHEN** 歌单 A 含曲目 a、b、c，歌单 B 含 b、c、d，用户运行 `music-tui --playlist-diff A --against-playlist B`
- **THEN** 标准输出只打印曲目 a 的 `艺术家<TAB>标题<TAB>路径` 一行
- **AND** 最后一行打印 `1 tracks in A only` 并退出 0

#### Scenario: 共有曲目

- **WHEN** 同样两个歌单且用户运行 `music-tui --playlist-diff A --against-playlist B --common`
- **THEN** 按 A 的顺序打印曲目 b、c 两行后打印 `2 common tracks` 并退出 0

#### Scenario: 另一歌单独有曲目

- **WHEN** 用户运行 `music-tui --playlist-diff A --against-playlist B --only-in-target`
- **THEN** 打印曲目 d 一行后打印 `1 tracks in B only` 并退出 0

#### Scenario: 歌单不存在与参数错误

- **WHEN** 任一歌单不存在
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 缺少 `--against-playlist`、任一为空白、`--common` 与 `--only-in-target` 同用、只给 `--common --against-playlist B` 或与 `--stats` 等其他模式组合
- **THEN** 以 2 退出并输出可读错误

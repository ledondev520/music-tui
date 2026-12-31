## ADDED Requirements

### Requirement: 按查询批量增删歌单曲目命令行

命令行 SHALL 支持 `--playlist-add-search <名称>` 与 `--playlist-remove-search <名称>` 并配合 `--query <查询>`：打开本地数据库后按与 `--search` 相同的查询语义与曲库顺序匹配曲目，`--playlist-add-search` 把尚未在歌单中的匹配曲目追加到歌单末尾，`--playlist-remove-search` 从歌单移除匹配的曲目；分别打印 `Added N tracks to <名称>` / `Removed N tracks from <名称>`（`favorites` 不区分大小写并显示为 `Favorites`）并退出 0。名称为空白、查询为空白、缺少 `--query` 或同时提供两个模式、与其他一次性模式同用时 SHALL 以退出码 2 退出；歌单不存在时 SHALL 输出可读错误并以 1 退出；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 按查询添加曲目

- **WHEN** 歌单 Road 含曲目 a，曲库中查询 `s:X` 匹配 a 与 b，用户运行 `music-tui --playlist-add-search Road --query "s:X"`
- **THEN** b 追加到 Road 且打印 `Added 1 tracks to Road` 并退出 0
- **WHEN** 再次运行同一命令
- **THEN** 打印 `Added 0 tracks to Road` 且歌单不变

#### Scenario: 按查询移除曲目

- **WHEN** 歌单 Road 含 a 与 b，用户运行 `music-tui --playlist-remove-search Road --query "t:alpha"`
- **THEN** a 被移除且打印 `Removed 1 tracks from Road`

#### Scenario: 收藏与错误

- **WHEN** 用户运行 `--playlist-add-search FAVORITES --query "t:alpha"`
- **THEN** 匹配曲目加入收藏歌单并打印含 `Favorites`
- **WHEN** 歌单 Missing 不存在或 `--query` 为空白或单独出现
- **THEN** 歌单不存在以 1 退出，参数错误以 2 退出

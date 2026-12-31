## ADDED Requirements

### Requirement: 歌单曲目列出命令行

命令行 SHALL 支持 `-playlist-tracks <名称>` / `--playlist-tracks <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），按歌单顺序为每首曲目打印一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空时回退专辑艺术家），最后打印 `<N> tracks` 后退出 0；空歌单只打印 `0 tracks`。名称为空白、歌单不存在时 SHALL 输出可读错误并退出非 0；与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 列出歌单曲目

- **WHEN** 歌单 Road 含曲目 A（艺术家 X）与曲目 B（艺术家 Y），用户运行 `music-tui --playlist-tracks Road`
- **THEN** 标准输出依次打印 `X<TAB>标题A<TAB>路径A`、`Y<TAB>标题B<TAB>路径B` 与 `2 tracks`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空歌单或无此歌单

- **WHEN** 歌单为空时运行 `--playlist-tracks Road`，或歌单不存在
- **THEN** 空歌单只打印 `0 tracks` 并退出 0；不存在时标准错误输出可读错误并退出非 0

### Requirement: 歌单曲目增删命令行

命令行 SHALL 支持 `-playlist-add <名称>` / `--playlist-add <名称>` 与 `-playlist-remove <名称>` / `--playlist-remove <名称>`，两者均配合可重复的 `-track <路径>` / `--track <路径>`（清理后路径与曲库一致比较）。`--playlist-add` SHALL 把匹配曲目按参数顺序追加到歌单末尾（已在歌单中的跳过）并打印 `Added N tracks to <名称>`；`--playlist-remove` SHALL 移除匹配曲目（已不在歌单的跳过）并打印 `Removed N tracks from <名称>`，均退出 0。任一路径为空、不受支持或不在曲库时 SHALL 输出可读错误并退出非 0 且 SHALL NOT 修改歌单。名称为空白、未提供 `--track`、`--track` 未配合这两个选项之一或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。这些模式 SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 追加曲目到歌单

- **WHEN** 曲库含 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `music-tui --playlist-add Road --track /m/a.mp3 --track /m/b.mp3`
- **THEN** Road 末尾按顺序包含 a、b，标准输出打印 `Added 2 tracks to Road` 并退出 0
- **AND** 再次运行同一命令打印 `Added 0 tracks to Road` 且不重复

#### Scenario: 移除歌单曲目

- **WHEN** 歌单 Road 含 a、b，曲库另有 c 但 c 不在 Road，用户运行 `music-tui --playlist-remove Road --track /m/a.mp3 --track /m/c.mp3`
- **THEN** 只移除 a（c 被跳过），标准输出打印 `Removed 1 tracks from Road` 并退出 0

#### Scenario: 路径无效时不修改歌单

- **WHEN** 用户运行 `--playlist-add Road --track /m/a.mp3 --track /m/unknown.mp3`
- **THEN** 标准错误输出可读错误并退出非 0，Road 保持不变

#### Scenario: 参数错误与冲突

- **WHEN** 用户只提供 `--playlist-add Road` 而无 `--track`，或提供 `--track /m/a.mp3` 而无 `--playlist-add`/`--playlist-remove`，或同时提供 `--playlist-tracks Road` 与 `--list-playlists`
- **THEN** 标准错误输出参数错误并退出非 0

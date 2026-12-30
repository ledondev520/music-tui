## ADDED Requirements

### Requirement: 歌单重命名命令行

命令行 SHALL 支持 `-rename-playlist <名称>` / `--rename-playlist <名称>` 与 `-rename-to <新名称>` / `--rename-to <新名称>`：应用 SHALL 在打开本地数据库后按名称查找歌单（名称 `favorites` 或本地化收藏名对应内置收藏歌单），把该歌单重命名为新名称并持久化，向标准输出打印 `Renamed <旧名> to <新名>` 后退出 0。只提供 `--rename-to` 而无 `--rename-playlist`、任一名称缺失或为空白、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在、目标名称为内置收藏歌单、或尝试重命名内置收藏歌单时 SHALL 向标准错误输出可读错误并退出非 0 且不修改数据。该模式 SHALL NOT 启动 TUI 或初始化音频。帮助输出 SHALL 列出这两个选项。

#### Scenario: 重命名歌单

- **WHEN** 数据库中存在歌单 Road 且用户运行 `music-tui --rename-playlist Road --rename-to Highway`
- **THEN** 歌单以名称 Highway 持久化（曲目与顺序不变）
- **AND** 标准输出打印 `Renamed Road to Highway` 并退出 0

#### Scenario: 歌单不存在或拒绝收藏

- **WHEN** 用户重命名不存在的歌单，或重命名 `favorites`
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 任何歌单都不被修改

#### Scenario: 缺少旧名称或新名称

- **WHEN** 用户只提供 `--rename-to X` 或提供的名称为空白
- **THEN** 输出参数错误并退出非 0

### Requirement: 歌单删除命令行

命令行 SHALL 支持 `-delete-playlist <名称>` / `--delete-playlist <名称>`：应用 SHALL 在打开本地数据库后按名称查找歌单（名称 `favorites` 或本地化收藏名对应内置收藏歌单），删除该歌单及其曲目关联，向标准输出打印 `Deleted playlist <名称>` 后退出 0。名称为空白、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在或为内置收藏歌单时 SHALL 向标准错误输出可读错误并退出非 0 且不修改数据。该模式 SHALL NOT 启动 TUI 或初始化音频。帮助输出 SHALL 列出该选项。

#### Scenario: 删除歌单

- **WHEN** 数据库中存在歌单 Road 且用户运行 `music-tui --delete-playlist Road`
- **THEN** 歌单 Road 及其曲目关联被删除
- **AND** 标准输出打印 `Deleted playlist Road` 并退出 0

#### Scenario: 删除不存在或收藏歌单

- **WHEN** 用户删除不存在的歌单或 `favorites`
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 歌单数据保持不变

#### Scenario: 名称为空或模式冲突

- **WHEN** 用户提供空白名称或同时提供 `--delete-playlist Road` 与 `--list-playlists`
- **THEN** 输出参数错误并退出非 0

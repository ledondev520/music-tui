## ADDED Requirements

### Requirement: 新建歌单命令行

命令行 SHALL 支持 `--create-playlist <名称>`：打开本地数据库后创建名为 `<名称>` 的空歌单（若已存在同名歌单则依次追加 ` (2)`、` (3)` 等后缀），打印 `Created playlist <实际歌单名>`。空白名称或与其他一次性模式同时提供 SHALL 以退出码 2 退出并输出可读错误；名称 `favorites`（不区分大小写）SHALL 被拒绝并以 1 退出。

#### Scenario: 创建空歌单

- **WHEN** 用户运行 `--create-playlist Road` 且不存在同名歌单
- **THEN** 创建一个名为 Road 的空歌单并输出 `Created playlist Road`
- **AND** 歌单列表查询包含该歌单且曲目数为 0

#### Scenario: 重名追加后缀

- **WHEN** 已存在名为 Road 的歌单且用户再次运行 `--create-playlist Road`
- **THEN** 新歌单命名为 `Road (2)` 并输出 `Created playlist Road (2)`

#### Scenario: 保留名与空名

- **WHEN** 用户运行 `--create-playlist favorites`
- **THEN** 以 1 退出并输出可读错误且不创建歌单
- **WHEN** 名称为空或同时传入其他一次性模式
- **THEN** 以 2 退出并输出可读错误

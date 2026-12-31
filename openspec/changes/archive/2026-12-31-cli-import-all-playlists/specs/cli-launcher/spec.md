## ADDED Requirements

### Requirement: 歌单批量导入命令行

命令行 SHALL 支持 `-import-all-playlists <目录>` / `--import-all-playlists <目录>`：打开本地数据库后按文件名字典序扫描该目录下所有 `.m3u` 文件（不递归子目录），逐个解析并以 M3U 文件基名作为歌单名导入新歌单（重名自动追加数字后缀，未匹配曲库路径静默跳过），完成后向标准输出打印 `Imported N playlists (M tracks)` 并退出 0；目录中没有 `.m3u` 文件时打印 `Imported 0 playlists (0 tracks)` 并退出 0。目录缺失、不是目录、任一 M3U 文件解析失败或读写出错时 SHALL 向标准错误输出可读错误并退出非 0。目录参数为空白或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改播放队列与播放状态。帮助输出 SHALL 列出该选项。

#### Scenario: 批量导入目录中的歌单

- **WHEN** 目录中有 `Road.m3u`（匹配 2 首曲目）与 `Late Night.m3u`（匹配 1 首曲目），用户运行 `music-tui --import-all-playlists /tmp/backup`
- **THEN** 创建歌单 Road 与 Late Night，标准输出打印 `Imported 2 playlists (3 tracks)` 并退出 0

#### Scenario: 重名自动后缀

- **WHEN** 数据库中已存在歌单 Road 且再次运行 `--import-all-playlists /tmp/backup`
- **THEN** 新导入的歌单命名为 `Road (2)`，原有 Road 保持不变

#### Scenario: 空目录

- **WHEN** 目录中没有 `.m3u` 文件时运行 `--import-all-playlists <目录>`
- **THEN** 标准输出打印 `Imported 0 playlists (0 tracks)` 并退出 0

#### Scenario: 参数错误

- **WHEN** 参数为空白或同时提供 `--import-all-playlists <目录>` 与 `--stats`
- **THEN** 标准错误输出参数错误并退出非 0

#### Scenario: 目录不存在或解析失败

- **WHEN** 用户提供不存在的目录或目录中含损坏的 M3U 文件
- **THEN** 标准错误输出可读错误并退出非 0

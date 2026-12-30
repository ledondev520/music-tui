## ADDED Requirements

### Requirement: 歌单列表命令行

命令行 SHALL 支持 `-list-playlists` / `--list-playlists`：应用 SHALL 在打开本地数据库后按歌单显示顺序（内置收藏在前，其后为手动顺序）向标准输出为每个歌单打印一行 `名称<TAB>曲目数`，然后退出 0；曲目数 SHALL 只统计仍存在于曲库中的曲目。空歌单列表 SHALL 不输出任何行并退出 0。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；与 `--export-playlist` 或 `--import-playlist` 同时提供时 SHALL 作为参数错误退出非 0；读取数据库失败时 SHALL 向标准错误输出可读错误并退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 列出歌单

- **WHEN** 数据库中存在收藏、两个歌单且用户运行 `music-tui --list-playlists`
- **THEN** 标准输出按显示顺序每行打印 `名称<TAB>曲目数`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空歌单列表

- **WHEN** 除收藏外没有任何歌单
- **THEN** 只输出收藏一行（若存在）且退出 0

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--list-playlists` 与 `--export-playlist Road`
- **THEN** 输出参数错误并退出非 0

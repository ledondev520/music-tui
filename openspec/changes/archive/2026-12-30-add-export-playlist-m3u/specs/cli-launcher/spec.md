## ADDED Requirements

### Requirement: 歌单导出命令行

命令行 SHALL 支持 `-export-playlist <名称>` / `--export-playlist <名称>` 与可选的 `-export-out <路径>` / `--export-out <路径>`：提供歌单名称时，应用 SHALL 在打开本地数据库后按名称查找歌单（名称 `favorites` 或本地化收藏名对应内置收藏歌单），把该歌单导出为 M3U 文件到指定路径（未指定时使用数据目录 `exports/<安全化歌单名>.m3u`），向标准输出打印包含曲目数与导出路径的一行摘要后退出 0；歌单不存在或写出失败时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；未提供 `-export-playlist` 却提供 `-export-out` SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出这两个选项。

#### Scenario: 导出到指定路径

- **WHEN** 用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u`
- **THEN** `/tmp/road.m3u` 写出该歌单的 M3U 内容
- **AND** 标准输出打印摘要并退出 0
- **AND** 不启动 TUI

#### Scenario: 歌单不存在

- **WHEN** 用户运行 `music-tui --export-playlist Missing`
- **THEN** 标准错误输出可读错误
- **AND** 退出码非 0

#### Scenario: 缺少歌单名称

- **WHEN** 用户只提供 `--export-out /tmp/x.m3u`
- **THEN** 输出参数错误并退出非 0

#### Scenario: 导出收藏歌单

- **WHEN** 用户运行 `music-tui --export-playlist favorites`
- **THEN** 导出内置收藏歌单的内容

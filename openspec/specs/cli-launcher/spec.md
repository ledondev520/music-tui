# cli-launcher Specification

## Purpose

定义 music-tui 命令行入口的启动参数处理：版本输出、帮助输出与位置参数语义，使安装者与脚本可以确认版本和用法，同时保持现有的音乐目录参数行为。

## Requirements

### Requirement: 版本输出

命令行 SHALL 支持 `-version`、`--version` 与 `-v` 参数，输出程序版本号后退出 0，且 SHALL NOT 启动 TUI、创建数据库或播放音频。版本号 SHALL 优先取构建时注入的版本字符串；未注入时 SHALL 尝试取 Go 模块构建信息中的版本；两者都不可用时 SHALL 输出 `dev`。

#### Scenario: 输出版本号

- **WHEN** 用户运行 `music-tui --version`
- **THEN** 进程输出包含当前版本号的一行文本
- **AND** 退出码为 0
- **AND** 不进入 TUI 界面

#### Scenario: 未注入版本

- **WHEN** 构建时未注入版本但模块构建信息包含版本号（如 `go install ...@v1.2.3`）
- **THEN** `--version` 输出该模块版本

#### Scenario: 未注入版本且无构建信息

- **WHEN** 二进制未注入版本号且构建信息没有模块版本
- **THEN** 输出 `dev`

### Requirement: 帮助输出

命令行 SHALL 支持 `-h` 与 `--help`，输出包含用法、位置参数含义与版本/帮助选项的简明帮助后退出 0，且 SHALL NOT 启动 TUI。

#### Scenario: 输出帮助

- **WHEN** 用户运行 `music-tui --help`
- **THEN** 输出用法说明
- **AND** 退出码为 0

### Requirement: 位置参数语义

除版本与帮助选项外，首个位置参数 SHALL 作为首次启动时的音乐目录；未提供位置参数且无持久化目录时 SHALL 回退到 `~/Music`（存在时）或当前目录。未知选项 SHALL 作为错误处理并输出可读提示后退出非 0。

#### Scenario: 指定音乐目录

- **WHEN** 用户运行 `music-tui ~/Music`
- **THEN** 首次启动使用该目录作为音乐目录

#### Scenario: 未知选项

- **WHEN** 用户运行 `music-tui --unknown-flag`
- **THEN** 输出可读错误并退出非 0
- **AND** 不启动 TUI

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

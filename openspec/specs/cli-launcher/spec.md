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

# Spec Delta

## MODIFIED Requirements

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

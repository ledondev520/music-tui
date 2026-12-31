## ADDED Requirements

### Requirement: Shell 补全脚本命令行

命令行 SHALL 支持 `--completion <shell>`：当 `shell` 为 `bash`、`zsh` 或 `fish` 时，向标准输出打印使用程序当前全部受支持选项生成的该 shell 补全脚本（包含 `--help` 列出的每个 `--flag`），退出 0，且 SHALL NOT 打开数据库、启动 TUI 或初始化音频。`shell` 缺失、空白或不属于上述三种时 SHALL 以退出码 2 退出并输出可读错误；与其他一次性模式同用时以退出码 2 退出。

#### Scenario: 生成 bash 补全

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** 标准输出包含 `complete -F _music_tui_complete music-tui` 与 `--stats`、`--queue-json` 等旗标
- **AND** 退出码为 0

#### Scenario: 生成 zsh 与 fish 补全

- **WHEN** 用户运行 `music-tui --completion zsh` 或 `--completion fish`
- **THEN** 输出分别包含 `#compdef music-tui` 与 `complete -c music-tui`，并列出全部长选项
- **AND** 退出码为 0

#### Scenario: 未知 shell 与模式冲突

- **WHEN** 用户运行 `music-tui --completion powershell`、`--completion`（缺少值）或 `--completion bash --stats`
- **THEN** 以 2 退出并输出可读错误

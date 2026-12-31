## MODIFIED Requirements

### Requirement: 帮助输出

命令行 SHALL 支持 `-h` 与 `--help`，打印用法与全部受支持选项的说明后以退出码 0 退出，且 SHALL NOT 打开数据库或启动 TUI。帮助输出 SHALL 以 `Usage: music-tui [music-dir]` 开头，选项按主题分组（General、Library、Playlists、Play queue、History & stats、Settings & data），每组以主题行开始、组间空一行，并 SHALL 列出全部受支持的命令行选项及其说明。

#### Scenario: 输出帮助

- **WHEN** 用户运行 `music-tui --help` 或 `music-tui -h`
- **THEN** 输出用法说明并列出全部选项
- **AND** 退出码为 0

#### Scenario: 选项按主题分组

- **WHEN** 用户运行 `music-tui --help`
- **THEN** 输出包含 `General:`、`Library:`、`Playlists:`、`Play queue:`、`History & stats:` 与 `Settings & data:` 分组标题
- **AND** 每个选项出现在其对应分组下

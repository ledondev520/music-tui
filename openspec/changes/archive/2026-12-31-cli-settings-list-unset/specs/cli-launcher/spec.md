## ADDED Requirements

### Requirement: 设置项列表命令行

命令行 SHALL 支持 `--list-settings` 与 `--list-settings-json`：打开本地数据库后 `--list-settings` 按设置键升序打印每行 `键<TAB>值`，`--list-settings-json` 输出键到值的 JSON 对象（无设置时 `{}`）；两者无设置时分别输出空与 `{}` 并退出 0，且 SHALL NOT 启动 TUI、初始化音频或修改数据。与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读取失败时输出可读错误并以 1 退出。

#### Scenario: 列出现有设置

- **WHEN** 数据库设置含 `volume=0.8` 与 `language=zh`，用户运行 `music-tui --list-settings`
- **THEN** 标准输出依次打印 `language<TAB>zh` 与 `volume<TAB>0.8` 并退出 0
- **WHEN** 用户运行 `music-tui --list-settings-json`
- **THEN** 输出可解析的 JSON 对象且 `volume` 为 `0.8`、`language` 为 `zh`

#### Scenario: 无设置

- **WHEN** 数据库没有任何设置时分别运行 `--list-settings` 与 `--list-settings-json`
- **THEN** 前者无输出，后者输出 `{}`，均退出 0

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--list-settings` 与 `--list-settings-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 删除设置项命令行

命令行 SHALL 支持可重复的 `--unset-setting <键>`：打开本地数据库后在单个事务内删除列出的全部设置键，向标准输出打印 `Removed N settings`（N 为实际删除的键数，重复键与不存在的键不计）后退出 0。最终结果中未列出的设置项 SHALL 保持不变。键为空白、未提供键值或与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；删除失败时输出可读错误并以 1 退出。

#### Scenario: 删除设置项

- **WHEN** 数据库设置含 `a=1`、`b=2`、`c=3`，用户运行 `music-tui --unset-setting a --unset-setting c --unset-setting missing --unset-setting a`
- **THEN** 仅剩 `b=2` 并打印 `Removed 2 settings` 并退出 0

#### Scenario: 参数错误与冲突

- **WHEN** 用户传入 `--unset-setting ""`、`--unset-setting "  "`，或同时传入 `--unset-setting a` 与 `--set-setting b=1` 或 `--list-settings`
- **THEN** 以 2 退出并输出可读错误

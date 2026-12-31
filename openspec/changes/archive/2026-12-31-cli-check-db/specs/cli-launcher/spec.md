## ADDED Requirements

### Requirement: 数据库完整性检查命令行

命令行 SHALL 支持 `--check-db`：打开本地数据库后执行完整性检查，健康时打印 `Database OK` 及 `Tracks: N`、`Playlists: N`（不含内置收藏）、`History: N`、`Settings: N` 摘要并退出 0；发现损坏时逐行打印 `Corrupt: <消息>` 并退出 1。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 健康数据库

- **WHEN** 数据库含 3 首曲目、1 个自建歌单、2 条历史与 5 个设置项，用户运行 `music-tui --check-db`
- **THEN** 输出 `Database OK`、`Tracks: 3`、`Playlists: 1`、`History: 2`、`Settings: 5` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--check-db` 与 `--check-db-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 数据库完整性检查 JSON 命令行

命令行 SHALL 支持 `--check-db-json`：输出 JSON 对象，含 `ok`（布尔）、`messages`（字符串数组，健康时为空数组）、`tracks`、`playlists`（不含内置收藏）、`history` 与 `settings`（整数）。健康时退出 0；发现损坏时仍输出该 JSON 对象（`ok` 为 `false`、`messages` 列出问题）并以 1 退出。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出检查 JSON

- **WHEN** 数据库健康且含 2 首曲目，用户运行 `music-tui --check-db-json`
- **THEN** 输出可解析 JSON，`ok` 为 `true`、`messages` 为 `[]`、`tracks` 为 2，退出 0

#### Scenario: 损坏时仍输出 JSON

- **WHEN** 完整性检查发现问题
- **THEN** 输出 `ok` 为 `false` 且 `messages` 非空的 JSON 对象并以 1 退出

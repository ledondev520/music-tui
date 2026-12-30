## ADDED Requirements

### Requirement: 队列预置命令行

命令行 SHALL 支持可重复的 `-queue <路径>` / `--queue <路径>`：应用 SHALL 在打开本地数据库后，把每个给定路径在现有曲库中按路径（清理后的绝对/相对形式一致比较）匹配曲目，并把匹配到的曲目 ID 按参数顺序追加到持久化播放队列末尾，已存在于队列的 ID SHALL 跳过且不改动其原有顺序；成功时向标准输出打印包含新增数量的摘要（`Queued N tracks`）并退出 0。路径不在曲库或不是受支持的音频文件时 SHALL 向标准错误输出可读错误并退出非 0，且 SHALL NOT 修改持久化队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改会话中最后播放曲目；与 `--export-playlist`、`--import-playlist` 或 `--list-playlists` 同时提供时 SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 预置队列

- **WHEN** 曲库包含路径 `/m/a.mp3` 与 `/m/b.mp3` 且用户运行 `music-tui --queue /m/a.mp3 --queue /m/b.mp3`
- **THEN** 持久化队列末尾追加这两个曲目 ID，顺序与参数一致
- **AND** 标准输出打印 `Queued 2 tracks` 并退出 0
- **AND** 不启动 TUI

#### Scenario: 跳过已在队列中的曲目

- **WHEN** 持久化队列已包含 `/m/a.mp3` 的曲目且再次运行 `--queue /m/a.mp3 --queue /m/b.mp3`
- **THEN** 只追加 `/m/b.mp3` 且摘要计数为 1

#### Scenario: 路径不在曲库

- **WHEN** 用户提供不在曲库中的路径或缺少 `--queue` 的参数
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 持久化队列保持不变

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--queue` 与 `--list-playlists` 或 `--export-playlist`
- **THEN** 输出参数错误并退出非 0

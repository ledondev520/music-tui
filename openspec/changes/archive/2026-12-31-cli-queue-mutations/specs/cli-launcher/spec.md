## ADDED Requirements

### Requirement: 队列移除命令行

命令行 SHALL 支持可重复的 `--queue-remove <路径>`：打开本地数据库后把持久化队列中匹配这些路径（清理后路径与曲库一致比较）的条目移除并保存，向标准输出打印 `Removed N tracks from the queue` 后退出 0（N 为实际移除的队列条目数，含重复出现的同一 ID）。未匹配任何曲库或未在队列中的路径 SHALL 静默跳过；路径为空白或与任何其他一次性模式同时提供时 SHALL 作为参数错误以退出码 2 退出；读写数据库失败时输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 移除队列曲目

- **WHEN** 持久化队列为 a、b、c 且曲库含 `/m/a.mp3`、`/m/b.mp3`、`/m/c.mp3`，用户运行 `music-tui --queue-remove /m/a.mp3 --queue-remove /m/c.mp3`
- **THEN** 队列只剩 b 并打印 `Removed 2 tracks from the queue` 并退出 0

#### Scenario: 跳过未知与不在队列的路径

- **WHEN** 队列为 a、b，用户运行 `--queue-remove /m/a.mp3 --queue-remove /m/unknown.mp3 --queue-remove /m/c.mp3`（c 在曲库但不在队列）
- **THEN** 队列只剩 b 并打印 `Removed 1 tracks from the queue` 并退出 0

#### Scenario: 参数错误与冲突

- **WHEN** 用户传入 `--queue-remove ""`，或同时传入 `--queue-remove /m/a.mp3` 与 `--clear-queue` 或 `--queue /m/b.mp3`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列悬空条目清理命令行

命令行 SHALL 支持 `--queue-prune`：打开本地数据库后移除持久化队列中已不在曲库的曲目 ID 并保存（剩余条目保持原顺序），向标准输出打印 `Removed N missing tracks from the queue` 后退出 0；没有悬空 ID 时 N 为 0 且队列不变（空队列保持为空）。该模式与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读写数据库失败时输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 清理悬空 ID

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库），用户运行 `music-tui --queue-prune`
- **THEN** 队列变为 a、b 并打印 `Removed 1 missing tracks from the queue` 并退出 0

#### Scenario: 无悬空 ID 与空队列

- **WHEN** 队列为 a、b 且都在曲库中
- **THEN** 队列不变并打印 `Removed 0 missing tracks from the queue` 并退出 0
- **WHEN** 队列为空
- **THEN** 队列保持为空并打印 `Removed 0 missing tracks from the queue` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-prune` 与 `--queue-tracks` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

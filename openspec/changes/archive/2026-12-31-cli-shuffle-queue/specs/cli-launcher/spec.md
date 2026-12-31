## ADDED Requirements

### Requirement: 队列随机重排命令行

命令行 SHALL 支持一次性模式 `--shuffle-queue`：打开本地数据库后以与 TUI `queue.shuffle` 相同的 Fisher-Yates 语义随机重排持久化队列的全部条目（含已不在曲库的悬空 ID），写回队列并打印 `Shuffled N queued tracks` 后退出 0（N 为队列条目总数；空队列或仅 1 项为无操作但仍打印摘要）。配合 `--dry-run` 时 SHALL NOT 修改队列，只打印 `Would shuffle N queued tracks` 并退出 0。该模式与其他一次性模式互斥（退出码 2 并输出可读错误）；读写数据库失败时输出可读错误并以 1 退出且不修改队列；SHALL NOT 启动 TUI、初始化音频或修改歌单与播放状态。

#### Scenario: 随机重排持久化队列

- **WHEN** 持久化队列含 4 首曲目，用户运行 `music-tui --shuffle-queue`
- **THEN** 标准输出打印 `Shuffled 4 queued tracks` 并退出 0
- **AND** 队列条目集合与长度不变（顺序可能改变）

#### Scenario: 空队列与单项队列

- **WHEN** 队列为空或只有 1 个条目时运行 `--shuffle-queue`
- **THEN** 队列不变并分别打印 `Shuffled 0 queued tracks` / `Shuffled 1 queued tracks` 并退出 0

#### Scenario: 试运行与冲突

- **WHEN** 用户运行 `music-tui --shuffle-queue --dry-run`
- **THEN** 打印 `Would shuffle N queued tracks` 并退出 0，队列顺序不变
- **WHEN** 用户同时传入 `--shuffle-queue` 与 `--stats` 或 `--queue-reverse`
- **THEN** 以 2 退出并输出可读错误

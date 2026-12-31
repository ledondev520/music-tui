## ADDED Requirements

### Requirement: 队列排序命令行

命令行 SHALL 支持 `--sort-queue` 配合 `--sort-by <字段>`（字段 `artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`，比较语义与本地曲库排序相同）：把持久化播放队列中仍在曲库的条目按所选字段稳定重排并写回，缺失曲目的条目保持在原索引位置不变，其余条目依次填入剩余位置；向标准输出打印 `Sorted N queued tracks`（N 为仍在曲库中的条目数）并退出 0。队列条目不超过 1 项时 SHALL NOT 修改队列且同样打印摘要。`--sort-queue` 与 `--sort-by` 必须成对出现；字段不属于允许集合、单独出现 `--sort-by` 或 `--sort-queue`、与其他一次性模式（含 `--sort-playlist`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；读写数据库失败时 SHALL 输出可读错误并以 1 退出；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 按标题排序队列

- **WHEN** 持久化队列含曲目 B 与曲目 A 且均在曲库中，用户运行 `music-tui --sort-queue --sort-by title`
- **THEN** 队列顺序变为 A、B 并打印 `Sorted 2 queued tracks`、退出 0

#### Scenario: 缺失条目保持位置

- **WHEN** 队列含 [B, ghost, A] 且 ghost 不在曲库、A 标题排在 B 之前，用户运行 `--sort-queue --sort-by title`
- **THEN** 队列变为 [A, ghost, B]，打印 `Sorted 2 queued tracks`

#### Scenario: 空队列与参数错误

- **WHEN** 队列为空时运行 `--sort-queue --sort-by title`
- **THEN** 打印 `Sorted 0 queued tracks` 并退出 0
- **WHEN** 用户只提供 `--sort-queue`、使用未知字段或同时提供 `--sort-playlist Road --sort-by title` 与 `--sort-queue`
- **THEN** 以 2 退出并输出可读错误

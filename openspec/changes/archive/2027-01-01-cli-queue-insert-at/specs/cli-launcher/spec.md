## ADDED Requirements

### Requirement: 队列指定位置插入命令行

命令行 SHALL 支持可重复的一次性模式 `--queue-insert <路径>…` 与 `--to-index <n>` 同用：把曲库中对应曲目按参数顺序插入持久化队列从 0 起始的 `n` 位置（越界夹紧到 `[0, 队列长度]`），跳过已在队列中的曲目，保留队列里已失效条目与其他条目顺序，打印 `Inserted <N> tracks into the queue at position <n+1>`；`--dry-run` SHALL 只打印 `Would insert <N> tracks into the queue at position <n+1>` 且不写库；路径为空、不是受支持音频或不在曲库中时退出 1 并输出可读错误；`--queue-insert` 未给出 `--to-index`、`--to-index` 为负、与 `--queue-move` 组合或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 插入到队列中间

- **WHEN** 队列为 A、B、C，用户运行 `--queue-insert /m/d.mp3 --to-index 1`
- **THEN** 队列变为 A、D、B、C 且输出 `Inserted 1 tracks into the queue at position 2`

#### Scenario: 越界与已入队曲目

- **WHEN** 队列为 A、B，用户运行 `--queue-insert /m/a.mp3 /m/c.mp3 --to-index 99`
- **THEN** A 被跳过，队列变为 A、B、C 且输出 `Inserted 1 tracks into the queue at position 3`

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--queue-insert /m/d.mp3 --to-index 0 --dry-run`
- **THEN** 输出 `Would insert 1 tracks into the queue at position 1` 且队列不变
- **WHEN** 用户运行 `--queue-insert /m/d.mp3`（缺少 `--to-index`）或 `--queue-insert /m/d.mp3 --to-index 0 --queue-move /m/a.mp3 --to-index 0`
- **THEN** 退出 2 并向标准错误输出可读错误

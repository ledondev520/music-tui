## ADDED Requirements

### Requirement: 队列指定位置插入查询匹配曲目命令行

命令行 SHALL 支持可重复的一次性模式 `--queue-insert-search <查询>` 与 `--to-index <n>` 同用：按共享搜索语义匹配曲库曲目（可配合 `--sort-by` 排序与 `--limit` 截断），把匹配曲目按顺序插入持久化队列从 0 起始的 `n` 位置（越界夹紧到 `[0, 队列长度]`），跳过已在队列中的曲目，保留队列里已失效条目与其他条目顺序，打印 `Inserted <N> tracks into the queue at position <n+1>`；`--dry-run` 只打印 `Would insert <N> tracks into the queue at position <n+1>` 且不写库；缺少 `--to-index`、查询为空、下标为负、与 `--queue-move` 或 `--queue-insert` 组合，或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询插入到队列位置

- **WHEN** 队列为 A、B、C，曲库中 C、D 匹配查询 `g:Jazz`，用户运行 `--queue-insert-search g:Jazz --to-index 1`
- **THEN** 队列变为 A、D、B、C 且输出 `Inserted 1 tracks into the queue at position 2`

#### Scenario: 排序截断与预演

- **WHEN** 用户运行 `--queue-insert-search g:Jazz --sort-by title --limit 1 --to-index 0 --dry-run`
- **THEN** 输出 `Would insert <N> tracks into the queue at position 1` 且队列不变

#### Scenario: 非法输入

- **WHEN** 用户运行 `--queue-insert-search g:Jazz`（缺少 `--to-index`）或 `--queue-insert-search g:Jazz --to-index 0 --queue-move /m/a.mp3 --to-index 0`
- **THEN** 退出 2 并向标准错误输出可读错误

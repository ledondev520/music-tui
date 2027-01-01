## ADDED Requirements

### Requirement: 歌单曲目插入队列指定位置命令行

命令行 SHALL 支持一次性模式 `--queue-playlist-insert <歌单名>` 与 `--to-index <n>` 同用：按歌单顺序取曲目（可配合 `--query` 过滤、`--sort-by` 排序与 `--limit` 截断），跳过已在队列中的曲目，把其余曲目插入持久化队列从 0 起始的 `n` 位置（越界夹紧到 `[0, 队列长度]`），保留已失效条目与其他条目顺序，打印 `Inserted <N> tracks into the queue at position <n+1>`；`--dry-run` 只打印 `Would insert <N> tracks into the queue at position <n+1>` 且不写库；未知歌单退出 1；缺少歌单名或 `--to-index`、下标为负或与其他队列写模式及其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 歌单曲目插入到队列位置

- **WHEN** 歌单 Road 含 C、D，队列为 A、B，用户运行 `--queue-playlist-insert Road --to-index 1`
- **THEN** 队列变为 A、C、D、B 且输出 `Inserted 2 tracks into the queue at position 2`

#### Scenario: 查询过滤、排序截断与跳过已存在

- **WHEN** 歌单含 A、C、D，队列已含 A，用户运行 `--queue-playlist-insert Road --query c --limit 1 --to-index 0`
- **THEN** 仅按过滤截断后的曲目参与插入，跳过已在队列中的曲目，其余按顺序插到位置 1

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--queue-playlist-insert Road --to-index 0 --dry-run`
- **THEN** 输出 `Would insert <N> tracks into the queue at position 1` 且队列不变
- **WHEN** 用户运行 `--queue-playlist-insert Road`（缺少 `--to-index`）或与 `--queue-playlist Road` 组合
- **THEN** 退出 2 并向标准错误输出可读错误

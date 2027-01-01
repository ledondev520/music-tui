## ADDED Requirements

### Requirement: 队列缺失条目移至末尾命令行

命令行 SHALL 支持一次性模式 `--queue-missing-last`：把持久化队列重排为仍在曲库中的条目在前、已失效（不在曲库）条目在后，两组各保持原有相对顺序；打印 `Moved <N> missing entries to the end of the queue`（无缺失条目时为 0 且不改动设置）；`--dry-run` 只打印 `Would move <N> missing entries to the end of the queue` 预览且不写库；与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 缺失条目移到末尾

- **WHEN** 队列为 A、Missing1、B、Missing2、C，用户运行 `--queue-missing-last`
- **THEN** 队列变为 A、B、C、Missing1、Missing2 且输出 `Moved 2 missing entries to the end of the queue`

#### Scenario: 预演与无缺失条目

- **WHEN** 用户运行 `--queue-missing-last --dry-run`
- **THEN** 输出 `Would move 2 missing entries to the end of the queue` 且队列不变
- **WHEN** 队列全部仍在曲库中，用户运行 `--queue-missing-last`
- **THEN** 输出 `Moved 0 missing entries to the end of the queue` 且顺序不变

#### Scenario: 非法组合

- **WHEN** 用户运行 `--queue-missing-last --queue-reverse`
- **THEN** 退出 2 并向标准错误输出可读错误

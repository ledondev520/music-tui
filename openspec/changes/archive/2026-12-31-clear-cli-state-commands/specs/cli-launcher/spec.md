## ADDED Requirements

### Requirement: 清空状态命令行

命令行 SHALL 提供 `--clear-queue`、`--clear-history`、`--clear-stats` 三个一次性模式，分别清空持久化播放队列、最近播放历史与播放统计，并分别打印 `Cleared N queued tracks`、`Cleared N history entries`、`Cleared N play stats`（N 为清空前的条目数，空状态为 0）。三者与自身及其他一次性模式互斥，冲突时退出码为 2 且不改动数据；清空任一状态 SHALL NOT 影响其余状态、曲库或歌单。

#### Scenario: 清空播放队列

- **WHEN** 持久化队列含 2 首曲目且用户运行 `--clear-queue`
- **THEN** 持久化队列清空并输出 `Cleared 2 queued tracks`
- **AND** 播放历史、播放统计与歌单保持不变

#### Scenario: 清空最近播放历史

- **WHEN** 播放历史有 1 条记录且用户运行 `--clear-history`
- **THEN** 历史清空并输出 `Cleared 1 history entries`
- **AND** 累计播放统计保持不变

#### Scenario: 清空播放统计

- **WHEN** 存在 1 条播放统计且用户运行 `--clear-stats`
- **THEN** 统计清空并输出 `Cleared 1 play stats`
- **AND** 播放历史保持不变

#### Scenario: 空状态

- **WHEN** 状态为空时运行对应清空模式
- **THEN** 输出以 0 结尾的汇总行并以 0 退出

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--clear-queue` 与 `--clear-history`，或同时传入 `--clear-stats` 与 `--stats`
- **THEN** 命令以 2 退出并输出可读错误
- **AND** 不改动任何状态

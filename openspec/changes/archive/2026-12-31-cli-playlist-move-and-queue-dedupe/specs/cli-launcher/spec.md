## ADDED Requirements

### Requirement: 歌单移动命令行

命令行 SHALL 支持 `--move-playlist <名称>` 配合 `--to-position <n>`：按 0 起始下标把非收藏歌单移动到显示顺序中的第 n 位（越界夹紧到 0 与末尾），打印 `Moved <名称> to position <1 起始位置>` 并以 0 退出；`--dry-run` 校验后打印 `Would move <名称> to position <位置>` 且不改动顺序。缺少或负数 `--to-position`、空白名称、移动内置收藏歌单或未知歌单 SHALL 以 1 或 2 退出并输出可读错误；该模式与其他一次性模式互斥（退出 2）。

#### Scenario: 移动到指定位置

- **WHEN** 非收藏歌单顺序为 A、B、C，用户运行 `music-tui --move-playlist C --to-position 0`
- **THEN** 顺序变为 C、A、B 并打印 `Moved C to position 1` 且退出 0

#### Scenario: 越界夹紧与干跑

- **WHEN** 顺序为 A、B、C，用户运行 `--move-playlist A --to-position 99 --dry-run`
- **THEN** 打印 `Would move A to position 3`，顺序保持 A、B、C

#### Scenario: 参数错误

- **WHEN** 用户传入 `--move-playlist A`（缺 `--to-position`）、`--to-position -1`、`--move-playlist favorites --to-position 0` 或与 `--stats` 同用
- **THEN** 以退出码 2 或 1 退出并输出可读错误，顺序不变

### Requirement: 队列去重命令行

命令行 SHALL 支持 `--dedupe-queue`：打开本地数据库后移除持久化队列中重复的曲目 ID，每首曲目保留首次出现的位置与顺序（悬空 ID 同样按首次保留），打印 `Removed N duplicate tracks from the queue` 并以 0 退出（无重复时 N 为 0 且队列不变）；`--dry-run` 打印 `Would remove N duplicate tracks from the queue` 且不写入。该模式与其他一次性模式互斥（退出 2）；读写数据库失败时以 1 退出并输出可读错误且不改动队列。

#### Scenario: 去除重复队列条目

- **WHEN** 持久化队列为 a、b、a、c、b，用户运行 `music-tui --dedupe-queue`
- **THEN** 队列变为 a、b、c 并打印 `Removed 2 duplicate tracks from the queue` 且退出 0

#### Scenario: 无重复与干跑

- **WHEN** 队列为 a、ghost、a 且用户运行 `--dedupe-queue --dry-run`
- **THEN** 打印 `Would remove 1 duplicate tracks from the queue`，队列仍为 a、ghost、a

#### Scenario: 互斥

- **WHEN** 用户同时传入 `--dedupe-queue` 与 `--clear-queue` 或其他一次性模式
- **THEN** 以 2 退出并输出可读错误

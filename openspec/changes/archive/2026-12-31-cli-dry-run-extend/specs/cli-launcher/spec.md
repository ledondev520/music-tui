## MODIFIED Requirements

### Requirement: 清理类命令行试运行

命令行 SHALL 支持 `--dry-run` 修饰旗标，配合 `--clear-queue`、`--clear-history`、`--clear-stats`、`--clear-lyrics-offsets`、`--clear-lyrics-cache` 或 `--unset-setting` 使用。提供该旗标时 SHALL NOT 修改任何持久化数据或删除缓存文件，只向标准输出打印与真实清理相同计数口径的预览摘要：`Would clear N queued tracks`、`Would clear N history entries`、`Would clear N play stats`、`Would clear N lyrics offsets`、`Would clear N lyrics cache entries`、`Would remove N settings`，并退出 0。`--dry-run` 单独出现或与任何不受支持的一次性模式同用时 SHALL 作为参数错误以退出码 2 退出并输出可读错误。

#### Scenario: 试运行不修改数据

- **WHEN** 已保存队列含 2 个 ID，用户运行 `music-tui --clear-queue --dry-run`
- **THEN** 打印 `Would clear 2 queued tracks` 并退出 0
- **AND** 再次运行 `music-tui --queue-tracks` 仍显示原队列

#### Scenario: 设置项试运行只统计存在的键

- **WHEN** 设置含 `volume` 与 `language`，用户运行 `music-tui --unset-setting volume missing volume --dry-run`
- **THEN** 打印 `Would remove 1 settings` 并退出 0
- **AND** `volume` 设置仍存在

#### Scenario: 未搭配清理模式

- **WHEN** 用户单独运行 `music-tui --dry-run`，或运行 `music-tui --stats --dry-run`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单与队列写操作试运行

命令行 SHALL 支持 `--dry-run` 配合 `--delete-playlist <名称>`、`--queue-remove <路径>…`、`--queue-prune`、`--playlist-add <名称> --track <路径>…` 与 `--playlist-remove <名称> --track <路径>…` 使用。提供该旗标时 SHALL NOT 修改歌单、队列或任何持久化数据，只打印与真实执行同口径的预览摘要并退出 0。

#### Scenario: 删除歌单试运行

- **WHEN** 歌单 Road 含 2 首曲目，用户运行 `music-tui --delete-playlist Road --dry-run`
- **THEN** 打印 `Would delete playlist Road with 2 tracks` 并退出 0
- **AND** 歌单 Road 仍存在

#### Scenario: 歌单增删试运行

- **WHEN** 用户运行 `music-tui --playlist-add Road --track /m/a.mp3 --track /m/missing.mp3 --dry-run`
- **THEN** 打印 `Would add 1 tracks to Road` 并退出 0
- **AND** 歌单 Road 曲目数不变

#### Scenario: 队列清理试运行

- **WHEN** 队列含 2 个悬空 ID，用户运行 `music-tui --queue-prune --dry-run`
- **THEN** 打印 `Would remove 2 missing tracks from the queue` 并退出 0
- **AND** 队列内容不变

### Requirement: 写操作试运行摘要与校验

提供 `--dry-run` 时，标准输出 SHALL 打印与真实执行相同计数口径的预览摘要（支持的写模式与摘要文案由「试运行支持的模式」规定）。运行期校验（歌单不存在、队列项不在队列、目录或数据库错误、参数空白等）SHALL 与不带 `--dry-run` 时相同并以相同非 0 退出码退出；`--dry-run` 单独出现或与不受支持的模式同用时 SHALL 以退出码 2 退出并输出可读错误。复制预览中的副本名 SHALL 与真实执行时将使用的唯一名称一致（不实际创建）；合并到不存在的目标歌单时预览 SHALL 报告将新建的歌单名。

#### Scenario: 摘要文案与口径

- **WHEN** 队列含 2 个悬空 ID，用户运行 `music-tui --queue-prune --dry-run`
- **THEN** 打印 `Would remove 2 missing tracks from the queue` 并退出 0
- **WHEN** 歌单 Road 含 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `--queue-remove /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 1 tracks from the queue` 并退出 0

#### Scenario: 校验与非法组合

- **WHEN** 歌单 Missing 不存在时运行 `music-tui --delete-playlist Missing --dry-run`
- **THEN** 向标准错误输出可读错误并以 1 退出
- **WHEN** 用户运行 `--dry-run` 单独出现或与 `--stats` 同用
- **THEN** 以 2 退出并输出可读错误

## ADDED Requirements

### Requirement: 试运行支持的模式

提供 `--dry-run` 时，排序/重排类、歌单管理类与队列入队类写模式 SHALL 被接受并只打印含 `Would` 前缀的预览摘要后退出 0：`--sort-playlist`、`--shuffle-playlist`、`--copy-playlist`、`--merge-playlist`、`--rename-playlist`、`--dedupe-playlist`、`--dedupe-all-playlists`、`--queue-playlist`、`--queue-playlist-next`、`--queue-move`、`--queue-reverse`、`--sort-queue`、`--playlist-add-search`、`--playlist-remove-search`。各模式摘要文案见相应试运行需求。

#### Scenario: 支持的写模式被接受

- **WHEN** 用户分别运行 `--sort-playlist Road --sort-by title --dry-run`、`--copy-playlist Road --dry-run`、`--queue-playlist Road --dry-run`、`--rename-playlist Road --rename-to Highway --dry-run`
- **THEN** 每条命令均退出 0 并打印相应 `Would ...` 摘要且不修改数据

#### Scenario: 不支持的模式仍拒绝

- **WHEN** 用户运行 `--queue-tracks --dry-run`、`--stats --dry-run` 或 `--search a --dry-run`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 顺序变更模式试运行

命令行 SHALL 支持 `--dry-run` 配合 `--sort-playlist`、`--shuffle-playlist`、`--dedupe-playlist`、`--dedupe-all-playlists`、`--queue-move`、`--queue-reverse` 与 `--sort-queue` 使用。提供该旗标时 SHALL NOT 修改歌单顺序、歌单曲目、持久化队列或任何数据，只打印上表中的预览摘要并退出 0。歌单可用曲目不超过 1 首时排序与去重预览 SHALL 仍打印摘要（如 `Would sort 1 tracks in Road by title`、`Would deduplicate Road: remove 0 tracks`）。

#### Scenario: 歌单排序与随机重排试运行

- **WHEN** 歌单 Road 含 3 首曲目，用户运行 `music-tui --sort-playlist Road --sort-by title --dry-run`
- **THEN** 打印 `Would sort 3 tracks in Road by title` 并退出 0
- **AND** Road 的曲目顺序保持不变
- **WHEN** 用户运行 `music-tui --shuffle-playlist Road --dry-run`
- **THEN** 打印 `Would shuffle 3 tracks in Road` 并退出 0
- **AND** Road 的曲目顺序保持不变

#### Scenario: 去重试运行

- **WHEN** 歌单 Road 含 3 首曲目且其中 1 首与另一首为同一首歌，用户运行 `music-tui --dedupe-playlist Road --dry-run`
- **THEN** 打印 `Would deduplicate Road: remove 1 tracks` 并退出 0
- **AND** Road 仍含 3 首曲目
- **WHEN** 用户运行 `music-tui --dedupe-all-playlists --dry-run`
- **THEN** 每个歌单打印一行预览并在末行打印 `Would deduplicate P playlists: remove N tracks`，所有歌单曲目不变

#### Scenario: 队列顺序试运行

- **WHEN** 持久化队列为 [Alpha, Beta]，用户运行 `music-tui --queue-move /m/a.mp3 --to-index 1 --dry-run`
- **THEN** 打印 `Would move Alpha to position 2` 并退出 0
- **AND** 队列仍为 [Alpha, Beta]
- **WHEN** 用户运行 `music-tui --queue-reverse --dry-run`
- **THEN** 打印 `Would reverse 2 queued tracks` 并退出 0
- **AND** 队列顺序不变
- **WHEN** 用户运行 `music-tui --sort-queue --sort-by title --dry-run`
- **THEN** 打印 `Would sort 2 queued tracks` 并退出 0
- **AND** 队列顺序不变

#### Scenario: 校验保持

- **WHEN** `--queue-move /m/unknown.mp3 --to-index 0 --dry-run` 或 `--sort-playlist Missing --sort-by title --dry-run`
- **THEN** 向标准错误输出可读错误并以 1 退出

### Requirement: 歌单新建与变更试运行

命令行 SHALL 支持 `--dry-run` 配合 `--copy-playlist`、`--merge-playlist`、`--rename-playlist`、`--playlist-add-search` 与 `--playlist-remove-search` 使用。提供该旗标时 SHALL NOT 新建、重命名、追加或移除任何歌单与曲目，只打印预览摘要并退出 0。

#### Scenario: 复制试运行

- **WHEN** 歌单 Road 存在且尚无副本，用户运行 `music-tui --copy-playlist Road --dry-run`
- **THEN** 打印 `Would copy Road to Road (copy)` 并退出 0
- **AND** 歌单列表不包含 Road (copy)
- **WHEN** 用户再次运行同一命令（仍无副本）
- **THEN** 仍打印 `Would copy Road to Road (copy)`

#### Scenario: 合并试运行

- **WHEN** 歌单 Source 含 3 首曲目，用户运行 `music-tui --merge-playlist Source --into-playlist Target --dry-run`
- **THEN** 打印 `Would merge N tracks into Target`（N 为源歌单中目标尚不存在的曲目数）并退出 0
- **AND** Target 曲目数不变
- **WHEN** 目标歌单 Brand New 不存在时运行 `--merge-playlist Source --into-playlist "Brand New" --dry-run`
- **THEN** 打印 `Would merge 3 tracks into Brand New` 并退出 0 且不创建歌单

#### Scenario: 重命名试运行

- **WHEN** 歌单 Road 存在，用户运行 `music-tui --rename-playlist Road --rename-to Highway --dry-run`
- **THEN** 打印 `Would rename Road to Highway` 并退出 0
- **AND** 歌单 Road 仍以原名存在

#### Scenario: 按查询增删试运行

- **WHEN** 歌单 Road 含曲目 a，查询 `s:X` 匹配 a 与 b，用户运行 `--playlist-add-search Road --query "s:X" --dry-run`
- **THEN** 打印 `Would add 1 tracks to Road` 并退出 0
- **AND** Road 仍只含 a
- **WHEN** 歌单 Road 含曲目 a，用户运行 `--playlist-remove-search Road --query "t:alpha" --dry-run`
- **THEN** 打印 `Would remove 1 tracks from Road` 并退出 0
- **AND** Road 曲目不变

### Requirement: 队列入队试运行

命令行 SHALL 支持 `--dry-run` 配合 `--queue-playlist <名称>` 与 `--queue-playlist-next <名称>` 使用。提供该旗标时 SHALL NOT 修改持久化队列，只打印将加入的曲目数并退出 0。

#### Scenario: 歌单入队试运行

- **WHEN** 歌单 Road 含 2 首曲目且队列为空，用户运行 `music-tui --queue-playlist Road --dry-run`
- **THEN** 打印 `Would queue 2 tracks from Road` 并退出 0
- **AND** 持久化队列仍为空
- **WHEN** 队列已含 Road 的全部曲目时运行 `--queue-playlist-next Road --dry-run`
- **THEN** 打印 `Would queue 0 tracks from Road` 并退出 0

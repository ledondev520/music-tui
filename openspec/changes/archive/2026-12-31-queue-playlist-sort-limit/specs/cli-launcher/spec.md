## ADDED Requirements

### Requirement: 队列入队与创建歌单的排序截断

命令行 SHALL 允许 `--search-queue <查询>`、`--queue-playlist <名称>`、`--queue-playlist-next <名称>` 与 `--create-playlist <名称> --query <查询>` 配合 `--sort-by <字段>` 与 `--limit <N>`：查询过滤后的曲目先按曲库排序字段稳定排序，再只保留前 N 首，随后执行入队 / 建单；`--dry-run` 预览计数、`Queued N tracks` / `Queued N tracks from <名称>` / `Created playlist <名称> (N tracks)` 摘要与队列 / 歌单实际写入数量均为排序截断后的数量。非法字段、非正 `--limit` 或与其他不支持的模式同用 SHALL 以退出码 2 退出；`--create-playlist --track` 的路径顺序 SHALL NOT 受 `--sort-by` 影响（仍按参数顺序）。

#### Scenario: 排序后入队前两首

- **WHEN** 曲库含标题 Alpha、Bravo、Charlie 且查询 `s:X` 匹配三首，用户运行 `music-tui --search-queue "s:X" --sort-by title --limit 2`
- **THEN** 只把 Alpha、Bravo 按该顺序加入队列并打印 `Queued 2 tracks`

#### Scenario: 按歌单排序建单

- **WHEN** 歌单 Road 含 Beta、Alpha、Gamma 且用户运行 `music-tui --create-playlist Sorted --query "s:X" --sort-by title --limit 2 --dry-run`
- **THEN** 打印包含 `(2 tracks)` 的预览摘要且不改动数据库

#### Scenario: 参数错误

- **WHEN** 用户运行 `--search-queue x --sort-by nope` 或 `--queue-playlist Road --limit 0`
- **THEN** 以退出码 2 退出并输出可读错误

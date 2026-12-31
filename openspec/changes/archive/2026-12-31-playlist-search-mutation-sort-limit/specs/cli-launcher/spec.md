## ADDED Requirements

### Requirement: 按查询增删歌单曲目的排序截断

命令行 SHALL 允许 `--playlist-add-search <名称>` 与 `--playlist-remove-search <名称>` 配合 `--sort-by <字段>` 与 `--limit <N>`：查询匹配的曲目先按曲库排序字段稳定排序并截断为前 N 首，再按该顺序尝试追加（跳过已在歌单的曲目）或移除（跳过不在歌单中的曲目）；`--dry-run` 的 `Would add/remove N tracks ...` 摘要与实际写入数量均为排序截断后的数量。非法字段、非正 `--limit` 或与其他不支持的模式同用 SHALL 以退出码 2 退出。

#### Scenario: 按标题排序后只追加前两首

- **WHEN** 曲库含 Alpha、Beta、Gamma 且查询 `s:X` 匹配三者，歌单 Road 为空，用户运行 `music-tui --playlist-add-search Road --query "s:X" --sort-by title --limit 2`
- **THEN** Road 只追加 Alpha、Beta 并打印 `Added 2 tracks to Road`

#### Scenario: 排序截断移除与试运行

- **WHEN** 歌单 Road 含 Alpha、Beta、Gamma，用户运行 `music-tui --playlist-remove-search Road --query "s:X" --sort-by title --limit 1 --dry-run`
- **THEN** 打印 `Would remove 1 tracks from Road` 且歌单不变

#### Scenario: 参数错误

- **WHEN** 用户运行 `--playlist-add-search Road --query x --sort-by nope` 或 `--playlist-remove-search Road --query x --limit 0`
- **THEN** 以退出码 2 退出并输出可读错误

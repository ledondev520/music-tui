## ADDED Requirements

### Requirement: 歌单差异过滤排序与截断

命令行 SHALL 允许 `--playlist-diff` 与 `--playlist-diff-json` 配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：先计算差异集合（`source_only` / `common` / `target_only`），再按与 `--search` 相同的搜索语义过滤曲目，随后按 `title`、`artist_album`、`album`、`format`、`year`、`duration` 或 `added` 稳定排序，最后只保留前 N 首；文本行的计数摘要、JSON 的 `count` 与 `tracks` 数组均为处理后的结果，`source`、`target` 与 `mode` 不变，未提供修饰旗标时输出与现状完全一致。非法字段、非正 `--limit`、空白查询或与不支持的模式同用 SHALL 以退出码 2 退出；两个模式保持只读。

#### Scenario: 过滤并截断差异曲目

- **WHEN** 歌单 A 含曲目 a、b、c 且歌单 B 含 b、c，用户运行 `music-tui --playlist-diff A --against-playlist B --query "s:X" --limit 1`
- **THEN** 只输出匹配查询的第一首仅源歌单曲目，摘要为 `1 tracks in A only`
- **WHEN** 用户运行 `--playlist-diff-json A --against-playlist B --common --sort-by title --limit 1`
- **THEN** JSON 对象 `mode` 为 `common`、`count` 为 1 且 `tracks` 只含排序后的第一首

#### Scenario: 参数错误

- **WHEN** 用户运行 `--playlist-diff A --against-playlist B --sort-by genre`，或 `--playlist-diff A --against-playlist B --limit 0`，或 `--playlist-diff A --against-playlist B --query " "`
- **THEN** 以退出码 2 退出并输出可读错误

## ADDED Requirements

### Requirement: 歌单比较 JSON 命令行

命令行 SHALL 支持 `--playlist-diff-json <源歌单>` 配合 `--against-playlist <另一歌单>` 与 `--common` / `--only-in-target`（比较语义、过滤与顺序与 `--playlist-diff` 一致）输出单个 JSON 对象：`source`、`target` 为解析后的歌单显示名（收藏为 `Favorites`），`mode` 为 `source_only`、`common` 或 `target_only`，`count` 为曲目数，`tracks` 每项字段同 `--playlist-tracks-json`（`id`、`artist`、`title`、`path`、`duration_ms`、`format`）。参数校验与 `--playlist-diff` 相同；与 `--playlist-diff` 或其他一次性模式同用退出 2；歌单不存在退出 1；不修改歌单。

#### Scenario: JSON 比较源歌单独有曲目

- **WHEN** 歌单 A 含 a、b、c，歌单 B 含 b、c、d，用户运行 `music-tui --playlist-diff-json A --against-playlist B`
- **THEN** 输出可解析 JSON，`source` 为 `A`、`target` 为 `B`、`mode` 为 `source_only`、`count` 为 1 且 `tracks[0].id` 为 `a`，退出 0

#### Scenario: 模式与空结果

- **WHEN** 用户运行 `--playlist-diff-json A --against-playlist B --common`
- **THEN** `mode` 为 `common` 且 `count` 为 2
- **WHEN** 用户运行 `--playlist-diff-json A --against-playlist B --only-in-target`
- **THEN** `mode` 为 `target_only` 且 `tracks[0].id` 为 `d`
- **WHEN** 两个歌单无交集且查询 `source_only`
- **THEN** `tracks` 为 `[]` 且 `count` 为 0

#### Scenario: 错误与互斥

- **WHEN** 任一歌单不存在
- **THEN** 以 1 退出并输出可读错误
- **WHEN** 用户同时传入 `--playlist-diff-json` 与 `--playlist-diff`、缺少 `--against-playlist` 或名字为空白
- **THEN** 以 2 退出并输出可读错误

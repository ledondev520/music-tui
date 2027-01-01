## ADDED Requirements

### Requirement: 歌单列表 JSON 缺失数字段

`--list-playlists-json` 输出的每个歌单对象 SHALL 包含整数字段 `missing`，值为该歌单 `playlist_tracks` 中已不在曲库的孤立行数量；没有缺失行时为 `0`。文本模式 `--list-playlists` 输出格式保持不变。

#### Scenario: JSON 报告缺失行

- **WHEN** 歌单 Road 含 1 条缺失行且用户运行 `--list-playlists-json`
- **THEN** Road 对应对象的 `missing` 字段为 `1`
- **AND** 无缺失行的歌单 `missing` 为 `0`

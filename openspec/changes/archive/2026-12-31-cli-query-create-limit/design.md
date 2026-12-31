# Design
- `runCreatePlaylist(st, name, paths, query string, dryRun bool, ...)`：`query` 非空时改用 `matchLibraryTracks` 取 ID，路径解析规则不变；`--dry-run` 仍用 `st.UniquePlaylistName` 计算唯一名，计数为匹配曲目数。
- 只读列表函数新增 `limit int` 参数（0 表示不截断）：`runListTracks`、`runListTracksJSON`、`runSearchTracks`（仅打印模式）、`runSearchJSON`、`runQueueTracksList`、`runQueueJSON`、`runPlaylistTracks`、`runPlaylistTracksJSON`；截断发生在排序 / 过滤之后、输出或导出 M3U 之前，摘要计数即截断后的长度。
- 校验：`--limit` 允许的配对扩展为上述八种模式；`--query` 允许 `--create-playlist`；`--create-playlist` 同时给 `--track` 与 `--query` 时报参数错误退出 2。
- 帮助与 README 行文案同步更新，不新增旗标。

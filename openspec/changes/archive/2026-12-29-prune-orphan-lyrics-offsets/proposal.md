## Why

按曲目保存的歌词偏移以 `lyrics_offset.<Track.ID>` 写入 `settings` 表，但曲库同步 prune 消失曲目或曲目路径变化（ID 由路径哈希得来）时从不清理这些键。长期使用后，`settings` 表会积累大量指向已不存在曲目的孤儿记录；每次打开设置或空闲时不会显示，但持久化数据无限增长，且路径复用的新曲目也不会受影响（ID 不同），属于只增不减的残留数据。

## What Changes

- 在 `internal/store` 新增 `PruneOrphanLyricsOffsets()`：删除 `settings` 表中 `key LIKE 'lyrics_offset.%'` 且后缀不再对应 `tracks.id` 的记录，返回删除数量。
- `PruneMissing` 清理消失曲目后（以及 `SyncDir` prune 之后）调用该清理；无孤儿时不产生额外删除。
- 新增测试：删除曲目并 prune 后，其 `lyrics_offset.<id>` 被移除，其他曲目偏移与无前缀设置保持不变；无曲目消失时不误删。
- 更新 `lyrics-playback` 与 `library-ingestion` 规格，补充孤儿偏移清理场景。

## Capabilities

- `lyrics-playback`：曲目从曲库移除后其持久化歌词偏移被清理。
- `library-ingestion`：曲库同步清理消失曲目时同步清理孤儿偏移设置。

## Impact

- 文件：`internal/store/db.go`、`internal/store/sync.go`（如需要）、`internal/store/settings_keys.go`（仅注释）、测试文件。
- 不受影响：现有曲目偏移值、设置表其他键、无轨迹曲目。

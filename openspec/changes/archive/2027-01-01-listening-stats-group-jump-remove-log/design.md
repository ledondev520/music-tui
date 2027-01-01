# 设计

## 决策

- **jump**：`jumpListeningStatsToPlaying` 保留 Top tracks 循环；未命中时取 `currentTrack` 对应库曲目（`findTrackByID`），按 `TopArtists` → `TopAlbums` → `TopGenres` 顺序用现有 `listeningStatsArtistMatch` / `listeningStatsAlbumMatch` / `listeningStatsGenreMatch` 匹配曲目所属分组，命中则把 `lsCursor` 设为对应线性下标并 `keepListeningStatsCursorVisible`。曲目不在曲库时直接走 `track_not_in_list`。
- **remove playlog**：抽出 `removeListeningStatsPlayLogFor(ids []string, label string)`，按传入 ID 集合过滤 `lsRows` 为 `after` 与 `removed`；仍使用 `undoPlayLogRemove` 快照与 `cmdRemovePlayLogTrack` 持久化（组行逐 ID 调用 `RemovePlayLogTrack`）。Top tracks 行调用时传入单 ID 与曲目标题；组行传入组内已加载曲目 ID 与 `listeningStatsGroupLabel(grp)`。为空不做任何修改。
- `x` 在组行上仅当至少加载到一条日志才写入撤销快照，行为与单曲一致。

## 备选方案

- `c` 只查 Top tracks：与实际可见组行不一致，放弃。
- 组行 `x` 每次都回调数据库多曲目删除命令：现有 `cmdRemovePlayLogTrack` 已按 ID 删除，循环调用足够且不新增存储接口。

## 文档职责

- 行为契约：`openspec/specs/playback-history/spec.md`。
- 用户文档：`README.md` 收听统计行与键表说明。
- 变更记录：`CHANGELOG.md`。

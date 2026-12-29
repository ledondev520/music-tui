## Context

`renderAddTrackResults` 需要判断每个可见曲目是否已在当前歌单（`plTracks`），并叠加 `addDelta` 的临时增删。`plTracks` 只在三处被赋值：打开歌单时清空（`nil`）、`playlistTracksLoadedMsg` 载入新切片，以及测试直接赋值。因此以「切片头（数据指针 + 长度）+ 当前歌单 ID」作为缓存键即可安全判断是否需重建。

## Decisions

- 在 `PlaylistState` 增加 `plTrackIDSet map[string]struct{}`、`plTrackSetData *library.Track`、`plTrackSetLen int`、`plTrackSetID string`。
- `playlistTrackSet()`：若长度 > 0 且 `&a.plTracks[0] == a.plTrackSetData` 且 `len == a.plTrackSetLen` 且当前歌单 ID 未变化且 map 非 nil，则直接复用；否则重建。空切片时缓存 nil/空。
- 注意避免取空切片首元素地址：仅在 `len > 0` 时比较 `&a.plTracks[0]`；长度 0 时只要 `plTrackSetLen == 0` 即命中（空集合），否则重建为空 map。
- 当前歌单 ID 取自 `a.currentPlaylist().ID`；当歌单列表尚未加载时为空串，不影响判断（plTracks 本身已清空）。
- `renderAddTrackResults`：`set := a.playlistTrackSet()` 然后按 `addDelta[id]` 覆写判断，保持原有语义（v>0 视为已加入，v<0 视为未加入，无条目则查 set）。
- `handleAddTracksAction`：inPlaylist 判断改为 `a.playlistHasTrack(t.ID)`，语义与原线性扫描一致。
- 新增基准 `BenchmarkRenderAddTracksPanel`（10k 曲库、10/10000 歌单曲目两档）与测试：缓存跨切片替换失效、`addDelta` 覆写、toggle 后 ✓ 标记正确。

## Why

会话持久化记录 `playlist_id`（退出时打开的歌曲）与 `playlist_cursor`（列表光标），但恢复时二者使用不一致：

- `maybeRestorePlaylistTracks` 直接用保存的 `playlist_id` 触发加载，而当前打开的歌曲由 `currentPlaylist()`（按 `listCursor` 取 `a.playlists[listCursor]`）决定。若退出后歌单顺序或数量变化（例如删除了排在前面的歌单），`listCursor` 指向另一首歌，于是界面显示歌曲 B 的标题，却加载歌曲 A 的曲目；`playlist_id` 在列表中已不存在时直接放弃恢复。
- 启动时若 `playlist_cursor` 超出重新加载后的列表长度，`playlistsLoadedMsg` 会夹紧光标，但恢复逻辑在此之前已按旧 ID 判断，可能加载错误歌曲。

## What Changes

- 启动恢复时以保存的 `playlist_id` 在已加载的 `a.playlists` 中定位歌曲，并把 `listCursor` 同步到该歌曲；找不到时回退 `playlistDepthList` 并把光标夹紧，避免显示标题与加载曲目不一致。
- `playlistTracksLoadedMsg` 的当前歌曲判断继续使用 `currentPlaylist().ID`，现在与加载的 `playlist_id` 一致。
- 新增测试：保存的 `playlist_id` 与 `listCursor` 不一致时以 ID 为准；已删除歌曲回退列表层。

## Capabilities

- `settings-session`：明确歌单层级恢复以歌曲 ID 为准。

## Impact

- 文件：`internal/tui/render_cache.go`、`internal/tui/handlers_more_test.go`（或新增测试文件）、`openspec/specs/settings-session/spec.md`（通过 delta）。
- 不受影响：`saveSession` 写入口径、歌单列表层恢复、`playlistTracksLoadedMsg` 逻辑。

## Why

导入 M3U/CSV 时 `ParseM3UReader` 只认非 `#` 的路径行。真实世界的许多 M3U（导出工具或手写列表）只有 `#EXTINF:<secs>,<Artist - Title>` 元数据行、路径行被省略或写成 `file://` URI，当前解析会得到空列表，导入一个空歌单且毫无提示。参考 foobar2000/VLC 等播放器：路径行优先；若整份列表没有任何路径行则以 `#EXTINF` 的标题按“艺术家 - 标题”回退匹配曲库；`file://` URI 解码为本地路径。

## What Changes

- `internal/library/m3u.go`：
  - `ParseM3UReader` 把 `file://` 路径行解码为本地路径（`url.PathUnescape`）。
  - 新增 `ParseM3UWithTitles(path) (paths, titles []string, err error)` 与 `ParseM3UReaderWithTitles(r)`：返回路径列表与所有 `#EXTINF` 标题（去重、按出现顺序）。
  - 新增 `MatchTrackPathsByTitle(tracks []Track, titles []string) (paths []string, missing []string)`：按 `M3UEntryTitle(t)` 大小写不敏感精确匹配标题，匹配多个候选时取曲库顺序第一个，返回去重后的曲目路径与未匹配标题。
- `cmd/music-tui/cli_playlist.go`（`runImportPlaylist`、`runImportAllPlaylists`）与 `cmd/music-tui/cli_queue.go`（`runImportQueue`、`runImportQueueNext`）：解析结果路径为空且存在 `#EXTINF` 标题时按标题匹配曲库路径；未匹配标题打印 `music-tui: <file>: no track matches "<title>"` 警告到 stderr 并继续。
- `internal/tui/actions_playlist.go`（`cmdImportPlaylist`）：同样在路径为空时回退按 `#EXTINF` 标题匹配。
- 文档：README 导入说明与 CHANGELOG。

## Impact

- Affected specs: library-ingestion, playlist-management
- Affected code: internal/library/m3u.go, cmd/music-tui/cli_playlist.go, cmd/music-tui/cli_queue.go, internal/tui/actions_playlist.go

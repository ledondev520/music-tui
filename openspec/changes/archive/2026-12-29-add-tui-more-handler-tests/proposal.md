## Why

仍有若干直接键位入口与可隔离状态函数为 0% 覆盖：

- `groups.go` 的 `handleGroupKey` / `handleGroupAction`（分组视图上下/首尾/下钻/返回/收藏）；
- `keys_overlays.go` 的 `handleHelpKey` / `handleInfoKey`（帮助与信息浮层滚动与关闭）；
- `keys.go` 的 `openSettings` / `closeSettings` / `restoreLocalFilter` / `setLibraryView` / `switchTab`（Tab 切换与本地过滤恢复）；
- `keys_playlist.go` 的 `handlePlaylistListAction`（打开/新建/重命名/删除确认）与 `handleInputAction` 路由；
- `render_cache.go` 的 `tickMarquees` / `refreshPlListMaxColW` / `maybeRestorePlaylistTracks` / `anchorPlaylistTrackCursor`；
- `render_lyrics.go` 的 `renderBrowseCursorLine`（浏览游标行）。
- `render.go` 的 `retroLabel`。

## What Changes

- 新增 `internal/tui/handlers_more_test.go` 覆盖上述入口的行为、边界与返回的 Cmd。
- 不改生产代码。

## Impact

- 能力：无行为变化；`skip_specs: true`。
- 文件：`internal/tui/handlers_more_test.go`。

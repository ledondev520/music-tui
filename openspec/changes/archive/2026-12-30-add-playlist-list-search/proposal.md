# Proposal: add-playlist-list-search

## Why

上一轮歌单曲目层级已支持 `/` 搜索，但歌单列表层（Playlist list level）在歌单较多时仍只能逐行滚动查找。成熟播放器（Spotify、Apple Music、MusicBee）的歌单/播放列表视图顶部都有搜索框。补上列表层搜索，使「歌单」Tab 两个层级行为一致：进入列表层按 `/` 或直接在列表层输入即可过滤歌单名（收藏歌单使用本地化名称匹配），`Esc` 清除过滤并恢复完整列表。

## What Changes

- 歌单列表层（`playlist.list` 作用域）支持 `/` 搜索：输入实时过滤 `a.playlists`（按 `playlistDisplayName(pl)` 大小写不敏感子串匹配），选中行保持对应真实歌单；`Enter` 打开当前选中歌单；`Esc` 清空查询并恢复完整歌单列表；搜索输入关闭后列表头部显示当前过滤 chip 与清除提示（复用现有 `searchFilterChip` 风格），无结果时显示包含查询词的空态与清除提示。
- 列表层过滤状态独立于歌单曲目层过滤（`plListFiltered []int` / `plListQuery string`），不修改 `a.playlists` 本身；光标 `listCursor` 在过滤激活时为显示索引，所有依赖当前歌单的逻辑（`currentPlaylist()`、`playlistDisplayName` 行渲染、打开歌单、重命名/删除、新建、保存会话光标）通过显示索引映射到真实歌单；过滤变化后自动夹紧光标。
- 键位注册表：`playlist.list` 作用域加入 `actionSearch`（`/`）；`esc` 在 `playlist.list` 中当过滤可见时解析为 `library.clear_filter`（条件绑定，位于无条件 `actionCancel` 之前，沿用 `playlist.tracks` 的模式），否则沿用现有行为。
- 帮助浮层、README 生成键位表、搜索过滤 chip 自动更新；`playlist.list` 的 short hints 槽位补充 Search。

### Non-Goals

- 不支持按曲目数量或创建时间过滤/排序；不改变歌单持久化与顺序。
- 不在列表层增加添加/移除曲目等新能力。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 歌单列表层搜索。
- `keybinding-system`: 歌单列表层搜索绑定与清除过滤绑定。

## Impact

- `internal/tui/state.go`: `PlaylistState` 增加 `plListFiltered []int`、`plListQuery string`。
- `internal/tui/playlist_search.go` 或新 `playlist_list_search.go`: `playlistListViewLen()`、`playlistListIndexOf(pos)`、`playlistListAt(pos)`、`applyPlaylistListFilter()`、`clearPlaylistListSearch()`、`currentPlaylist()` 通过显示索引解析。
- `internal/tui/keys_playlist.go`: `handlePlaylistListAction` 导航/打开使用显示长度和映射；搜索输入路径复用 `scopeInputSearch`（新的 `playlistListSearchScope()`）。
- `internal/tui/keys_search.go` / `keys.go` / `update.go`: 搜索输入分派与值变化分支识别列表层作用域。
- `internal/tui/keymap.go`: 绑定 `actionSearch` 到 `scopePlaylistList`，`esc` 条件 `clear_filter`。
- `internal/tui/render_tab_playlist.go`: 列表层渲染搜索头/过滤 chip/空态/`visibleWindow` 使用显示长度与映射；`playlistDisplayName` 过滤匹配。
- `internal/tui/render_cache.go`: `syncPlaylistRowMarquee`、`clampPlaylistCursor` 使用显示映射。
- 测试与 golden：新 `playlist_list_search_test.go`，`help.golden`/`profile/*/help.golden` 因新绑定刷新；`playlist_list_rows_test.go` 适配。
- `openspec/specs/playlist-management/spec.md`、`openspec/specs/keybinding-system/spec.md`、`CHANGELOG.md`。

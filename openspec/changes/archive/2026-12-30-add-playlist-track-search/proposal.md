## Why

本地曲库（Tracks/Albums/Artists）支持 `/` 实时搜索并带前缀过滤，但歌单曲目
列表没有搜索能力：大歌单里找一首歌只能逐行滚动。歌单曲目列表和本地列表
共用 `TrackListContext` 引擎，补齐搜索可以让两个层级行为一致，也是成熟播放器
（cmus、ncmpcpp、termusic 等）的标配能力。

## What Changes

- 歌单曲目层级（depth == tracks）的 scope `playlist.tracks` 绑定 `library.search`（`/`），
  进入搜索输入态后输入框与 footer 显示在共享列表头部（复用现有 `scopeInputSearch`
  与 `overlaySearch`），按共享搜索语义过滤当前歌单曲目。
- 搜索时在歌单内维护过滤后的位置索引（`plFiltered`/`plQuery`）：`Count`/`TrackAt`/
  `PlayingPos` 读过滤视图，光标在过滤结果内移动；`clear_filter`/`Esc` 清除查询
  恢复完整歌单并还原光标。
- 头部过滤 chip 复用 `searchFilterChip`；空结果复用 `no_search_results` +
  `search_clear_hint` 空态提示。
- 从歌单内触发搜索时不切到 Local tab，搜索在歌单曲目列表上生效；`library.search`
  在 `scopePlaylistTracks` 可用。
- 重新加载歌单曲目（添加/移除/撤销/重扫/切换歌单）后重算过滤结果；切换歌单或
  返回歌单列表时清空歌单内搜索状态。
- 更新 `playlist-management`、`library-browsing`、`keybinding-system` 规格，
  重新生成 README 键位表。

## Capabilities

- `playlist-management`：歌单曲目层级支持 `/` 搜索与过滤状态可见。
- `library-browsing`：搜索语义在歌单曲目层级与本地列表一致。
- `keybinding-system`：`library.search` / `library.clear_filter` 覆盖 `playlist.tracks`。

## Impact

- 文件：`internal/tui/context_playlist.go`、`internal/tui/keys_tracklist_shared.go`、
  `internal/tui/keys_search.go`、`internal/tui/keys_playlist.go`、`internal/tui/keys.go`、
  `internal/tui/keymap.go`、`internal/tui/update.go`、`internal/tui/state.go`、
  `internal/tui/render_tracklist_shared.go`、`internal/tui/render_cache.go`、
  `internal/tui/i18n.go`（如需要）、新测试 `internal/tui/playlist_search_test.go`。
- 不影响：本地搜索、添加曲目面板搜索、歌单整理/排序语义、goldens（除非新键位
  影响生成的帮助/README 块——`go generate ./...` 更新 README）。

## 1. 状态与过滤

- [x] 1.1 `PlaylistState` 增加 `plListFiltered`/`plListQuery`；实现 `playlistListViewLen`/`playlistListIndexOf`/`playlistListAt`/`playlistListCursor`/`applyPlaylistListFilter`/`clearPlaylistListSearch`/`playlistListFilterVisible`。
- [x] 1.2 `currentPlaylist()`、`clampPlaylistCursor`、`syncPlaylistRowMarquee` 改为经显示映射解析。

## 2. 键位与输入

- [x] 2.1 `keymap.go` 绑定 `/` 与条件 `esc`（clear_filter）到 `playlist.list`；short hints 槽位更新。
- [x] 2.2 `handlePlaylistListAction` 处理搜索/清除/显示长度导航/打开前清过滤；`handleSearchAction`、`forwardToInput`、`update.go` 识别列表层搜索作用域。

## 3. 渲染

- [x] 3.1 `renderPlaylistListLevel` 支持搜索输入头、过滤 chip、清除提示、空态、显示窗口与行映射；空歌单保持现状。

## 4. 测试与文档

- [x] 4.1 新增 `playlist_list_search_test.go`（过滤、保留选中、打开、清除、空态、层级独立、chip、Ascii 无色）；刷新 help golden。
- [x] 4.2 `go generate ./...` 回填 README；门禁：gofmt、go vet、go test、-race、golangci-lint、openspec validate --all --strict。
- [x] 4.3 CHANGELOG [Unreleased]，归档并 squash 提交。

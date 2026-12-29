## Context

上述入口都是 test-facing 包装或纯状态函数，可用 `testApp()` 与 `store.Open` 临时库直接驱动。

## Goals / Non-Goals

- Goals：覆盖分组导航、浮层滚动、设置开关、Tab 切换、歌单列表动作、渲染缓存辅助函数与浏览行渲染。
- Non-Goals：不涉及真实播放器/音频设备；不测 `cmdToggleChip` 需要外部 `p2chip` 的执行路径。

## Decisions

- 分组测试：构造 2 个专辑、`view = libraryViewAlbums`，驱动 `handleGroupKey` 的 `j/k/g/G/enter/esc` 与 `L`。
- `handleHelpKey`：`activeOvl = overlayHelp`，`j` 增加 `ovlScrollRow`，`k` 减少且不低于 0，`Esc` 关闭。
- `switchTab`：从 Local 切到 Playlist 返回 `cmdLoadPlaylists` 或 `cmdLoadPlaylistTracks`；Playlist 空列表时返回加载命令。
- `handlePlaylistListAction`：用含 2 个歌单的 `playlists` 验证导航、`Enter` 返回加载命令、`N` 进入输入态、`F2` 重命名仅非 Favorites、`d` 打开确认、Favorites 不响应重命名/删除。
- `renderBrowseCursorLine`：直接调用并断言输出可见宽度 `w` 且包含歌词文本与 `─`。
- `maybeRestorePlaylistTracks`：`restorePlaylistID` 存在且对应歌单在列表时返回命令并清空字段；不存在时返回 nil 且清空。
- `anchorPlaylistTrackCursor`：当前曲目在 `plTracks` 时移动 `trackCursor`。

## Risks / Trade-offs

- 低风险：仅新增测试。

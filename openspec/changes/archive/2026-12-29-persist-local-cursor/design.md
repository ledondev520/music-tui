## Context

`saveSession` 已写入 `last_active_tab`、`playlist_depth`、`playlist_cursor`、`playlist_track_cursor` 与 `playlist_id`，但 Local Tab 的 `cursorPos` 仅在存在当前曲目时由 `seedLibraryTracks` 重新定位。`restoredPrefs` 结构体按字段分别承载；新增字段零值即合法默认。

## Goals / Non-Goals

- Goals：Local 列表光标在无播放曲目或播放曲目不可见时保持上次位置；不改变「有会话曲目时定位到该曲目」的既有行为。
- Non-Goals：不持久化滚动偏移（列表为居中可见窗口，由光标推导）；不改变 `playlist_cursor` 语义。

## Decisions

- `store.KeyLocalCursor = "local_cursor"`；`saveSession` 始终写入 `strconv.Itoa(a.cursorPos)`。
- `restorePreferences` 读取非负整数到 `restoredPrefs.localCursor`（非法/负数回退 0）。
- `seedLibraryTracks(tracks, sess)` 当前签名保留：`NewApp` 在调用前把 `prefs.localCursor` 存入 App 的新字段 `restoreLocalCursor int`，`seedLibraryTracks` 先夹紧恢复到 `cursorPos`，若随后按 `LastTrackID` 找到可见曲目再覆盖为 `filteredPos`。测试可直接设置字段验证。
- 备选：把 `localCursor` 作为 `seedLibraryTracks` 新参数——签名在包内仅一处调用但仍影响测试调用点，新字段更简单且语义清晰。

## Risks / Trade-offs

- 若用户退出时处于搜索过滤状态，`cursorPos` 是过滤后下标；重启时搜索框为空（未持久化），恢复位置对应完整列表同一行号，可能不是原曲目。与歌单光标同样按行号恢复，可接受。

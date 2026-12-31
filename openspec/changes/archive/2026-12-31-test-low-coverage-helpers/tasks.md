# Tasks
- [x] 1.1 新增 `internal/tui/playback_helpers_test.go`：seek/seek-and-resume/pause/prev/nextUntriedCandidate/applyVolume/stopPlayer/cmdQuit。
- [x] 1.2 新增 `internal/tui/lyrics_active_test.go`：`syncLyricsActive` 偏移、回弹、同行不回弹。
- [x] 1.3 新增 `internal/tui/input_action_and_misc_test.go`：`handleInputAction` 分派、`iconPlayMode`、`settingsValue` 多行、`tick`、`T` 回退、`localTrackListCtx` 钻取、`applyPlaylistFilter` 清空保留、重复查询。
- [x] 1.4 `internal/library/search_test.go`：`TrackMatchesTokens` 两路径。
- [x] 1.5 `internal/store/playlist_test.go`：`DuplicatePlaylistNamed` 显式名、重名后缀、缺失 ID。
- [x] 1.6 `cmd/music-tui/main_test.go`：`runCheckDB`/`runCheckDBJSON` 损坏库与已关闭库分支。
- [x] 2. 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。

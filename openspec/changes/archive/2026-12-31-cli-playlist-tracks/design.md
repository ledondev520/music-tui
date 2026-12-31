# Design

- 复用 `lookupPlaylistForCLI`（`favorites` 不区分大小写映射到内置收藏歌单），歌单不存在时按现有文案 `music-tui: playlist not found: <name>` 输出到 stderr 并返回 1。
- `--track` 使用 `stringListFlag` 收集（与 `--queue` 一致）。路径解析复用 `runQueueTracks` 的规则：`filepath.Clean(strings.TrimSpace(p))`，先校验非空与 `library.IsSupportedAudio`，再按清理后的路径在 `st.AllTracks()` 映射中查找；任一路径失败时输出 `music-tui: not an audio file: <原路径>` 或 `music-tui: track not in library: <原路径>` 并返回 1，且在任何写操作之前返回。
- `runPlaylistTracks`：`st.GetPlaylistTracks(pl.ID)` 后按 `runSearchTracks` 的打印规则输出（`Artist` 为空回退 `AlbumArtist`，经 `library.SanitizeDisplayText`），最后一行 `fmt.Sprintf("%d tracks", len(tracks))`。
- `runPlaylistAddTracks`：逐个 ID 调用 `IsTrackInPlaylist`，不存在则 `AddTrackToPlaylist(pl.ID, id, count)` 并计数；重复路径只计一次。输出 `Added N tracks to <pl.Name>`。
- `runPlaylistRemoveTracks`：逐个 ID 调用 `IsTrackInPlaylist`，存在则 `RemoveTrackFromPlaylist` 并计数；输出 `Removed N tracks from <pl.Name>`。
- 参数校验：
  - `--playlist-add` / `--playlist-remove` / `--playlist-tracks` 提供但值为空白 → 参数错误（退出 2）。
  - `--playlist-add` 或 `--playlist-remove` 未提供任何 `--track` → 参数错误。
  - 提供 `--track` 但既无 `--playlist-add` 也无 `--playlist-remove` → 参数错误。
  - 三个新 flag 计入 `modeCount`，与任何其他一次性模式（含 legacyCount）组合时走现有冲突提示；冲突提示 switch 增加三个分支。
- 帮助文本新增三行；README 歌单功能行补充命令行说明。

## Verification

- `cmd/music-tui/main_test.go`：参数解析（合法、冲突、缺 `--track`、空白名称、孤立 `--track`、帮助包含）；`runPlaylistTracks` 输出与空歌单；`runPlaylistAddTracks` 追加、跳过重复、缺失路径不改歌单、收藏歌单；`runPlaylistRemoveTracks` 移除、缺失曲目跳过、无效路径不改歌单。
- 全套门禁 + `openspec validate --all --strict`。

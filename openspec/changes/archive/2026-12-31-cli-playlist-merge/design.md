# Design

- `cliArgs` 增加 `mergePlaylist, intoPlaylist string`。
- 校验：`mergeSet := flagProvided(fs, "merge-playlist")`、`intoSet := flagProvided(fs, "into-playlist")`；`mergeSet && strings.TrimSpace(*mergePlaylist)==""` → `--merge-playlist requires a source playlist name`；`mergeSet != intoSet` → `--merge-playlist requires --into-playlist`；`intoSet && strings.TrimSpace(*intoPlaylist)==""` → `--into-playlist requires a destination playlist name`；`strings.EqualFold(strings.TrimSpace(*mergePlaylist), strings.TrimSpace(*intoPlaylist))` → `--merge-playlist and --into-playlist must differ`。两者均计入 `modeCount`（`mergeSet` 一次；`intoSet` 配对选项不计），冲突 switch 加 `--merge-playlist` 分支。
- `runMergePlaylist(st, srcName, dstName, stdout, stderr)`：
  - `src, ok := lookupPlaylistForCLI(st, srcName, stderr)`（不存在报错返回 1）；`srcTracks, err := st.GetPlaylistTracks(src.ID)`。
  - 目标解析：`dst, ok := lookupPlaylistForCLI(st, dstName, stderr)` 若 `!ok` 则 `st.CreatePlaylist(strings.TrimSpace(dstName))`（重名按 `uniquePlaylistName` 规则追加数字后缀 —— `CreatePlaylist` 本身不保证唯一？检查：`CreatePlaylist` 直接插入给定名，重复名会并存。改用 `CreatePlaylistFromTrackIDs(dstName, nil)`? 它接受 ids 并创建唯一名歌单，返回计数 0；或者调用 `st.CreatePlaylist` 前先用 `GetPlaylists` 检查重名并 `uniquePlaylistName` 未导出。简单方案：目标不存在时用 `st.CreatePlaylistFromTrackIDs(dstName, ids)` 一步创建并写入全部源曲目，打印 `Merged N tracks into <新名>`；存在时逐首 `IsTrackInPlaylist`/`AddTrackToPlaylist`。
  - 统计 `added`：目标存在时对每个源曲目 ID（GetPlaylistTracks 已只含库内曲目、顺序即源顺序）：若不在目标则 `count, _ := st.PlaylistTrackCount(dst.ID)` + `AddTrackToPlaylist(dst.ID, id, count)` 并 `added++`；输出 `Merged %d tracks into %s`（目标名用 `dst.Name`；不存在时用返回的新歌单名）。空源歌单 added=0 输出 `Merged 0 tracks into <目标名>`（目标不存在时仍创建空歌单？为一致：目标不存在且源为空时创建空歌单并打印，或直接创建。采用 CreatePlaylistFromTrackIDs 返回歌单名）。
  - `favorites` 作为目标时若内置行不存在：先 `EnsureFavorites()` 再 `lookupPlaylistForCLI`（或 `lookupPlaylistForCLI` 直接返回 `Playlist{ID:"favorites",Name:"favorites"}`，写入 `AddTrackToPlaylist("favorites", ...)` 需要行存在 —— sqlite `playlist_tracks.playlist_id` 是否有 FK？EnsureFavorites 确保行存在更稳：在 `runMergePlaylist` 目标为 favorites 时调用 `st.EnsureFavorites()` 并把目标名设为 `Favorites`）。
- 帮助文本两行：`--merge-playlist <name>`、`--into-playlist <name>`。
- README 歌单行补 CLI 说明。

## Verification

- `cmd/music-tui/main_test.go`：解析/冲突/缺配对/同名/空白；`runMergePlaylist` 合并去重、目标不存在创建、源为 favorites、空源、源不存在不改目标。
- 全套门禁 + `openspec validate --all --strict`。

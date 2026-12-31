# Design
- 存储层：`Store.ReversePlaylist(playlistID string) error` 在事务中读取 `orderedValidTrackIDs`，`n < 2` 直接提交（no-op），否则 `slices.Reverse` 后按现有 `ReorderPlaylist` 的更新语句写入 0..n-1 位置；空 ID 为 no-op。
- CLI：`cliArgs.reversePlaylist string`；旗标 `--reverse-playlist`（帮助 Playlists 组 `--reverse-playlist <name> reverse the named playlist's tracks and exit`）；`reversePlaylistSet` 校验空白名称、纳入 `--dry-run` 允许列表与模式互斥计数与 `case` 分支。
- `runReversePlaylist(st, name string, dryRun bool, stdout, stderr io.Writer) int`：`lookupPlaylistForCLI` → `GetPlaylistTracks` 得到当前曲库内曲目数 → 干跑 `Would reverse %d tracks in %s\n` → 否则 `st.ReversePlaylist(pl.ID)` 后 `Reversed %d tracks in %s\n`；显示名用 `playlistDisplayName(pl)`（Favorites 大写）。
- `main.go` 分派放在 `shufflePlaylist` 之后。

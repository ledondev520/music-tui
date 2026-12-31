# Design

- `cliArgs` 增加 `sortPlaylist`, `sortBy`, `copyPlaylist`, `copyTo string`。
- 解析校验：
  - `sortBySet := flagProvided(fs, "sort-by")`；`sortPlaylistSet := flagProvided(fs, "sort-playlist")`；`copyPlaylistSet` / `copyToSet`。
  - `--sort-playlist` 值为空白 → 参数错误；`--sort-by` 值为空白或不在允许字段集合 → 参数错误（`library.ParseSortOrder` 对未知值回退 artist_album，会静默；因此先按 `library.SortOrderKey` 各枚举生成白名单 `artist_album,title,album,year,duration,format,added` 校验，未知输出 `music-tui: unknown --sort-by field: <值>`）。
  - `--sort-playlist` 与 `--sort-by` 必须成对出现（缺一报错 `--sort-playlist requires --sort-by` / `--sort-by requires --sort-playlist`）。
  - `--copy-playlist` 空白 → 参数错误；`--copy-to` 无 `--copy-playlist` → 参数错误；`--copy-to` 提供但空白 → 参数错误。
  - 四个新 flag 计入 `modeCount`（`sortPlaylistSet`, `copyPlaylistSet` 各计一次；`--sort-by`/`--copy-to` 是配对修饰符不计入），冲突 switch 增加 `--sort-playlist` / `--copy-playlist` 分支。
- `runSortPlaylist(st, name, fieldKey, stdout, stderr)`：
  - `lookupPlaylistForCLI`；`order := library.ParseSortOrder(fieldKey)`；`tracks, err := st.GetPlaylistTracks(pl.ID)`；`library.SortTracks(tracks, order)`；若 `len(tracks) > 1` 取 `ids := make([]string,len)` 并 `st.ReorderPlaylist(pl.ID, ids)`（`ReorderPlaylist` 期望全部 ID）；打印 `Sorted %d tracks in %s by %s`（使用传入字段字符串原样）。
  - 注：`SortTracks` 的 artist_album 原地按默认顺序排序。
- `runCopyPlaylist(st, name, newName, stdout, stderr)`：
  - `lookupPlaylistForCLI`；若 `newName != ""`：`DuplicatePlaylist` 固定命名 `<orig> (copy)`，不支持自定义目标名。检查 `DuplicatePlaylist` 实现：`fn` 自动取 unique 名称；无 `newName` 参数。为支持 `--copy-to`，在 store 新增 `DuplicatePlaylistNamed(playlistID, name string) (Playlist, error)`：现有 `DuplicatePlaylist` 变为 `return s.DuplicatePlaylistNamed(playlistID, "")`，内部 `if name == ""` 使用 `<orig> (copy)` 经 `uniquePlaylistName`，否则校验非空白并 `uniquePlaylistName(name)`（复用同名递增逻辑？若用户显式名称与现有重名，按现有 `uniquePlaylistName` 递增保一致）。
  - 打印 `Copied %s to %s`（原名、新名）。
- 收藏歌单：`DuplicatePlaylist` 对 `favorites` 可用（生成普通歌单）。`--sort-playlist favorites` 允许排序（与 TUI 一致）。
- 帮助文本两行：`--sort-playlist <name>`、`--sort-by <field>`、`--copy-playlist <name>`、`--copy-to <name>`（四行或合并说明）。
- README 歌单行补 CLI 说明。

## Verification

- `cmd/music-tui/main_test.go`：解析/冲突/非法字段/缺配对；`runSortPlaylist` 排序结果（title 与 year 两种、空歌单）；`runCopyPlaylist` 默认名与 `--copy-to`、同名递增、缺失错误。
- `internal/store/playlist_test.go`：`DuplicatePlaylistNamed` 自定义名与重名后缀、原文实现委托后既有测试仍过。
- 全套门禁 + `openspec validate --all --strict`。

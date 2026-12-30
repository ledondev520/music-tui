# Design

## 解析 `library.ParseM3U`

- `ParseM3UReader(r io.Reader) ([]string, error)`：逐行 `bufio.Scanner`（缓冲 1MB）；`strings.TrimSpace`；跳过空行与 `#` 开头行（`#EXTM3U`、`#EXTINF`、注释）；其余视为路径；按出现顺序去重（map 记录已见 exact string）。
- `ParseM3U(path string) ([]string, error)`：打开文件解析，路径非绝对时按 `filepath.Dir(path)` `filepath.Join` 解析为绝对路径（`filepath.Clean`）；含 `://` 的 URL 原样保留；`filepath.Abs` 失败时保留原样。错误：文件打不开返回包裹错误；空文件/全注释返回空切片 nil 错误。
- 不回退 Windows `\` 分隔符（Linux 上 `filepath.IsAbs` 足够；`C:\...` 视为相对原样返回不报错）。

## 存储 `ImportPlaylist(name string, paths []string) (Playlist, int, error)`

- `strings.TrimSpace(name)` 为空返回错误。
- 事务外：查所有 tracks 路径 → ID 映射（`SELECT id, path FROM tracks`），按 `paths` 顺序映射命中 ID（去重）。
- 唯一命名：与 `DuplicatePlaylist` 共享 `uniquePlaylistName(base string) (string, error)`：`base`；若已存在则 `base (2)`、`base (3)`…（Duplicate 改用 `base (copy)` 作为首候选：抽成 `uniquePlaylistName(prefix string, first string)` 或各自简单实现，避免过度抽象：Duplicate 保留既有逻辑，Import 使用 `base` / `base (2)` / `base (3)`）。
- `CreatePlaylist(name)` 后事务写入 playlist_tracks（连续 position 0..n-1）；无命中曲目也创建空歌单并返回 0。
- 返回 `(pl, len(hitIDs), nil)`。
- CLI 默认名称：`strings.TrimSuffix(filepath.Base(m3uPath), filepath.Ext(m3uPath))`（空 → `imported`）。

## TUI 导入输入

- `playlistInputMode` 增加 `playlistInputImport`；`enterPlaylistImportInput()`：`inputMode = playlistInputImport`、`renamePlaylistID=""`、`nameInput.SetValue("")`、`Placeholder = T("playlist_import_prompt")`、`Focus()`。
- `handleNameInputAction` 的 `actionCommitName`：`prevMode == playlistInputImport` → `a.cmdImportPlaylist(name, "")`? 需要名称与路径：输入框内容即路径；歌单名取路径基名。提交 `path := name`，`importPlaylistName(path)` 生成名称，`cmdImportPlaylist(path, name)`。
- `renderPlaylistListLevel` 输入行提示：`playlistInputImport` 使用 `T("playlist_import_prompt")` 作为 prompt 文本（无 ":" 后缀? 与其他一致加 `": "`）；`syncNameInputWidth` 同步。
- `actionPlaylistImport`（`b`，playlist.list）→ `enterPlaylistImportInput()` 并返回 `a.nameInput.Focus()`。
- `cmdImportPlaylist(path, name)`：`library.ParseM3U(path)` 失败返回 `playlistImportedMsg{err}`；`st.ImportPlaylist(name, paths)`；成功返回 `playlistImportedMsg{plID, name, count}` 并带重载列表（返回 `playlistsLoadedMsg`? 采用新消息 `playlistImportedMsg{playlists []store.Playlist, playlistID, name string, count int, err error}`；Update 成功时更新 `a.playlists`、`refreshPlaylistListFilter`、`focusPlaylistInList(playlistID)`、`refreshPlListMaxColW`、`syncPlaylistRowMarquee`、`statusMsg = fmt.Sprintf(T("playlist_imported"), count, name)`；错误时 `statusMsg = fmt.Sprintf(T("playlist_import_error"), err)`。2 秒过期。
- 状态码：`playlist_imported` = "Imported %d tracks into %s" / "已导入 %d 首曲目到 %s"；`playlist_import_error` = "Import failed: %s" / "导入失败：%s"；`playlist_import_prompt` = "M3U file path" / "M3U 文件路径"。`action_playlist_import` = "Import M3U playlist" / "从 M3U 导入歌单"；`hint_playlist_import` = "Import" / "导入"。

## CLI

- `parseArgsFull` 增加 `-import-playlist`、`-import-name`；`-import-name` 单独出现报错退出 2。
- `main` 在 `cli.exportPlaylist` 分支之后、加载设置之前处理 `cli.importPlaylist`：调用 `runImportPlaylist(st, path, name, stdout, stderr)`；默认名称由路径推导；解析失败/无命中? 无命中仍成功（0 首）；失败 stderr + 退出 1；成功 stdout `Imported N tracks into <name>` 退出 0。

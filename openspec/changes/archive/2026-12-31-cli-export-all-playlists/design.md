# Design

- `cliArgs` 增加 `exportAllPlaylists bool`、`exportDir string`。
- 校验：`exportAllSet := flagProvided(fs, "export-all-playlists")`、`exportDirSet := flagProvided(fs, "export-dir")`；`exportDirSet && !exportAllSet` → `--export-dir requires --export-all-playlists` 退出 2；`exportDirSet && strings.TrimSpace(*exportDir)==""` → 参数错误。`exportAllSet` 计入 `modeCount`，冲突 switch 加分支 `--export-all-playlists cannot be combined with other modes`。
- `runExportAllPlaylists(st, dir, stdout, stderr)`：
  - `pls, err := st.GetPlaylists()`；`if dir == "" { d, _ := store.DataDir(); dir = filepath.Join(d, "exports") }`；否则用 `filepath.Clean(strings.TrimSpace(dir))`。
  - 对每个 pl：`tracks, err := st.GetPlaylistTracks(pl.ID)`；名称：Favorites → `T?` CLI 没有 tui 的 i18n `playlist_favorites_name`；TUI 使用 `T("playlist_favorites_name")`（"Favorites" / "收藏"），CLI 用 `"Favorites"`？为与 TUI 导出一致：TUI `cmdExportFilteredPlaylists` 用 `T("playlist_favorites_name")` 在运行时语言下；CLI 默认英文界面 → "Favorites"。使用常量 `"Favorites"`。`path := uniquePath(filepath.Join(dir, library.SanitizeFilename(name)+".m3u"))`；实现本地 `uniqueExportPathFor(path)` 与 TUI 的 `uniqueExportPath` 相同逻辑（CLI 与 tui 分属 main/tui 包无法共用，复制小函数）。
  - `library.WriteM3U(path, tracks)` 失败返回 1 并打印 `music-tui: export playlists: %v`。
  - 打印 `Exported %d playlists to %s`。
- 帮助文本两行 `--export-all-playlists`、`--export-dir <dir>`。
- README 歌单行补充。

## Verification

- `cmd/music-tui/main_test.go`：解析/冲突/`--export-dir` 单独使用报错/帮助文本；导出 2 个歌单到临时目录生成 2 文件且内容正确；再次导出生成 `-2` 文件不覆盖；空库打印 0。
- 全套门禁 + `openspec validate --all --strict`。

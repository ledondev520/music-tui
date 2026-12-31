# Design

- `cliArgs` 增加 `importAllPlaylists string`。
- 参数：`importAll := fs.String("import-all-playlists", "", "import every M3U file in a directory as playlists and exit")`；`importAllSet := flagProvided(fs, "import-all-playlists")`；值为空白 → `music-tui: --import-all-playlists requires a directory` 退出 2；计入 `modeCount`，冲突 switch 增加分支 `--import-all-playlists cannot be combined with other modes`。帮助文本新增一行。
- `runImportAllPlaylists(st, dir, stdout, stderr)`：
  - `info, err := os.Stat(dir)`；err → `music-tui: import playlists: %v` 返回 1；`!info.IsDir()` → `music-tui: import playlists: %s is not a directory` 返回 1。
  - `entries, err := os.ReadDir(dir)`；过滤 `!e.IsDir()` 且 `strings.EqualFold(filepath.Ext(e.Name()), ".m3u")`；按 `e.Name()` 排序（ReadDir 已按文件名排序）。
  - 逐个 `paths, err := library.ParseM3U(filepath.Join(dir, name))`；err → stderr `music-tui: read m3u %s: %v` 返回 1；`pl, count, err := st.ImportPlaylist(library.M3UImportName(path), paths)`；err → 返回 1；`playlists++`; `tracks += count`。
  - 打印 `Imported %d playlists (%d tracks)`。
- README 歌单行补 `--import-all-playlists <目录>`。

## Verification

- `cmd/music-tui/main_test.go`：解析/冲突/空白/帮助；导出后批量导入恢复两个歌单、同名再导入得到 ` (2)` 后缀、空目录打印 0、缺失目录/非目录/坏文件报错。
- 全套门禁 + `openspec validate --all --strict`。

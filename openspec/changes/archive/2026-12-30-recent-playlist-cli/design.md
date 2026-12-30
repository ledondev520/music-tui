# Design

- `cliArgs` 新增 `listPlaylists bool`；`parseArgsFull` 注册 `--list-playlists`（`-list-playlists` 自动支持），并在同时提供 `--export-playlist` 或 `--import-playlist` 时返回参数错误（退出 2）。
- `main()` 在导出/导入模式之前处理 `--list-playlists`：`st.GetPlaylists()` 后逐行输出 `fmt.Fprintf(stdout, "%s\t%d\n", pl.Name, pl.TrackCount)`，使用存储名（收藏显示为 `Favorites`，与数据库一致），错误时标准错误输出并退出 1。
- 帮助文本新增一行选项说明。

## 验证

- `TestParseArgsListPlaylists`、`TestParseArgsListPlaylistsConflict`：解析成功/冲突。
- `TestRunListPlaylists`：临时库建收藏与两个歌单，断言输出行与顺序、退出码。

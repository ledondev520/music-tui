# Design

## M3U 格式

```
#EXTM3U
#EXTINF:215,Miles Davis - Blue in Green
/music/miles/kind_of_blue.flac
```

- 时长取 `track.Duration` 秒（`int64(track.Duration / time.Second)`，负值归 0）。
- 标题行使用 `DisplayTitle()`；若艺术家非空，前缀 `displayArtist` 近似为 `Artist`（`library` 包无 `displayArtist`；导出标题用 `track.DisplayTitle()`，EXTINF 标题部分为 `Artist - Title`（艺术家为空时仅标题））。
- 路径行写 `track.Path`；换行/回车替换为空格，空路径跳过。
- 原子写：同目录 `os.CreateTemp` → 写 → `Close` → `os.Rename`；失败清理临时文件。

## 安全文件名

- `sanitizePlaylistFilename(name string) string`：把 `/`、`\`、控制字符、`:`、`?`、`*`、`"`、`<`、`>`、`|` 替换为 `_`；去除首尾空白和点；空结果用 `playlist`；限制长度 80 字节（按 rune 截断）。
- 默认导出目录：`store.DataDir()/exports`；`exportPlaylistPath(name)` 返回该目录下 sanitized + `.m3u`，并 `os.MkdirAll`。

## TUI

- `actionPlaylistExport ActionID = "playlist.export_m3u"`，`E`，scope `scopePlaylistList`，Group groupObject，LabelKey `hint_playlist_export`（"Export"），DescKey `action_playlist_export`（"Export playlist to M3U" / "导出歌单为 M3U"）。
- `handlePlaylistListAction`：`actionPlaylistExport` → `pl := a.currentPlaylist()`；空 ID 返回 nil；返回 `a.cmdExportPlaylist(pl.ID, pl.Name)`。
- `cmdExportPlaylist(playlistID, name)`：`st == nil` 返回 `playlistExportedMsg{err: errors.New(...)}` 或 noop? 约束：用新消息 `playlistExportedMsg{path string, count int, err error}`；`tracks, _ := st.GetPlaylistTracks(id)`；`path, err := exportPlaylistPath(name)`；写失败返回 `err`；成功返回 path/count。
- `Update` 处理 `playlistExportedMsg`：成功 → `statusMsg = fmt.Sprintf(T("playlist_exported"), msg.path)`；失败 → `statusMsg = fmt.Sprintf(T("playlist_export_error"), msg.err)`；2 秒过期。

## CLI

- `parseArgs` 增加 `-export-playlist`、`-export-out` 字符串选项；`parseArgs` 返回值扩展为结构体或新增参数？最小改动：新增包级 `exportPlaylistName`/`exportOutPath`? 保持 `parseArgs(args, out, errOut) (run bool, musicDir string, code int)` 签名兼容既有测试，改为增加新函数 `parseExportArgs`? 更清晰：把 `parseArgs` 返回 `(opts cliOptions, code int)` 会改动大量测试。选择：在 `parseArgs` 内解析新 flag，并把它们存入包级 `exportRequest`？测试并行风险。
  采用新签名方案：新增 `cliMode`? 现有测试调用 3 值签名多处（main_test.go 8 处）。折中：保留 `parseArgs` 原签名并新增 `parseArgsFull(args, out, errOut) (args parsedArgs)` 由 `parseArgs` 委托并丢弃扩展字段，main 调用 `parseArgsFull`。`parsedArgs{run bool, musicDir string, code int, exportPlaylist string, exportOut string}`。
- `-export-playlist` 与 `-export-out` 共存；`-export-out` 不带 `-export-playlist` 报错退出 2。
- `runExport(st, name, outPath, stdout, stderr) int`：name 为 `favorites` 或本地化名称时匹配收藏歌单（`store.FavoritesPlaylistID`），否则 `store.GetPlaylistByName(name)`；未找到 → stderr `playlist not found: <name>`，返回 1；写出 `library.WriteM3U`，失败 stderr 返回 1；成功 stdout `Exported <n> tracks to <path>`（`n = len(tracks)`），返回 0。默认输出路径用 `exportPlaylistPath` 同规则（放在 `internal/library`? sanitize 在 `library` 包导出 `SanitizeFilename` 供 tui 与 main 共用）。
- main 在 `store.Open` 后、`audio.NewPlayer` 前处理导出请求并 `os.Exit(code)`（先 `st.Close()`）。

## 规格

- 键位：`E` 在 playlist.list；与曲目列表 `E`（queue.insert_next）不冲突（不同 scope）；帮助/README 生成。

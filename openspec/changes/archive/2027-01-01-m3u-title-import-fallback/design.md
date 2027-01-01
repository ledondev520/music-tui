## Context

`ParseM3UReader` 逐行扫描，忽略空行与 `#` 开头行，返回去重路径；`ParseM3U(path)` 再将相对路径解析到文件所在目录。导入方：CLI `runImportPlaylist` / `runImportAllPlaylists` / `runImportQueue` / `runImportQueueNext` 与 TUI `cmdImportPlaylist` 都先拿路径列表，再交给 `store.ImportPlaylist` 或队列写入按路径匹配曲库。

## Decisions

1. **file:// URI**：路径行 `strings.HasPrefix(line, "file://")` 时去掉 scheme，用 `url.PathUnescape` 解码；`file:///x/a.mp3` → `/x/a.mp3`。解码失败按原文保留。解码后的路径参与去重与相对路径解析（已是绝对路径所以不再拼接目录）。
2. **标题采集**：`#EXTINF:` 行格式 `#EXTINF:<secs>,<title>`；title 为第一个逗号之后到行尾（去掉 `\r`、首尾空白）。独立函数 `ParseM3UReaderWithTitles` 返回 `(paths, titles)`；`ParseM3UReader` 保持签名仅返回 paths；`ParseM3UWithTitles(path)` 对路径做与 `ParseM3U` 相同的相对路径解析。
3. **回退**：只在 `len(paths) == 0 && len(titles) > 0` 时触发（路径行存在就完全按路径导入，不混合标题匹配，保持既有行为可预测）。调用方读取曲库曲目（CLI: `st.AllTracks()`；TUI: `a.st.AllTracks()`）后调用 `library.MatchTrackPathsByTitle`，得到路径列表再走原导入逻辑；未匹配标题通过 stderr 警告（CLI）或忽略（TUI，状态栏成功提示已报告命中数）。
4. **匹配规则**：标题先 `strings.TrimSpace`、转小写；与 `strings.ToLower(M3UEntryTitle(t))` 精确相等，或与 `strings.ToLower(t.DisplayTitle())` 精确相等（兼容只写标题不写艺术家的 `#EXTINF`）。多个曲目命中同一标题时只取曲库顺序第一个并跳过其余（保持一份 M3U 条目对应一首曲目的语义）。
5. **测试**：`internal/library/m3u_test.go`（`file://` 解码、标题采集、`MatchTrackPathsByTitle`）；`cmd/music-tui/main_import_extinf_test.go`（仅 `#EXTINF` 的歌单/队列导入与未匹配警告）。

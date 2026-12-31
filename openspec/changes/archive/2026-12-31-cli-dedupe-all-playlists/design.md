# Design: 全部歌单去重命令行

## 决策

- 抽取 `dedupePlaylistTracks(tracks []library.Track) (ids []string, removed int)` 纯函数（输入歌单曲目、输出保序 ID 列表与移除数），`runDedupePlaylist` 与 `runDedupeAllPlaylists` 共用，避免语义漂移；写库仍由调用方 `st.RewritePlaylistTracks` 完成（removed > 0 时才写）。
- 遍历 `st.GetPlaylists()`（内置收藏在首位，存在即处理，显示名 `Favorites`）顺序与 `--list-playlists` 一致；每个歌单先 `GetPlaylistTracks`。单个歌单读取/写入失败立即返回 1，不吞错。
- 汇总行格式 `Deduplicated M playlists: removed K tracks`，与逐歌单行 `Deduplicated <名称>: removed N tracks` 并列清晰可 grep。

## 备选

- 通过 shell 循环 `--list-playlists-json` + `--dedupe-playlist`：需外部工具拼接且无法在单事务内报告汇总，弃用。

# Design

- 动作ID `playlist.export_filtered`，键 `W`（未被占用），作用域仅 `scopePlaylistList`。
- 新命令 `cmdExportFilteredPlaylists()`：复制当前过滤结果对应歌单（无过滤则为光标选中歌单；如果过滤为空返回 `playlistExportedMsg` 风格的新消息 `playlistBatchExportedMsg{count, dir, err}`）。
- 在 goroutine 内对每个歌单调用 `st.GetPlaylistTracks(pl.ID)` 与 `library.WriteM3U(path, tracks)`；目标目录通过 `exportPlaylistPath` 的目录部分（`DataDir/exports`）；文件名冲突时在 basename 追加 `-2`..`-N`（已存在文件或不重复时跳过）。
- `Update` 处理消息：成功显示 `playlist_batch_exported`（"Exported %d playlists to %s" / "已导出 %d 个歌单到 %s"）；失败显示 `playlist_export_error`；空结果 `no_search_results` 相关提示复用 `playlist_exported`? 定义 `playlist_batch_exported` 与 `playlist_batch_export_empty`。

## 备选方案

- 只导出选中歌单：已有 `w`，无增量价值，否决。

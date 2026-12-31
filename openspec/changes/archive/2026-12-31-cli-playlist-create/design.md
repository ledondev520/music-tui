# Design: 新建歌单命令行

## 命名

`Store.CreatePlaylist(name)` 不做重名检查（TUI 新建走输入校验）。CLI 需要与 `--merge-playlist` 新建目标、`--copy-playlist` 一致的后缀规则，因此新增 `Store.CreateUniquePlaylist(name string) (Playlist, error)`：内部调用 `uniquePlaylistName(name)` 生成不重名名称后 `CreatePlaylist`。`favorites`（不区分大小写）被拒绝，返回错误。

`--import-playlist` / `--import-all-playlists` 已经通过 `ImportPlaylist` 使用 `uniquePlaylistName`；本次只补空歌单入口。

## 行为与输出

- 成功：`Created playlist <实际名称>`，退出 0。
- 名称空白：`music-tui: --create-playlist requires a playlist name`，退出 2。
- 名称为 `favorites`：`music-tui: cannot create the reserved name favorites`，退出 1。
- 冲突模式由 `modeCount` 统一处理（加入 `--create-playlist` 分支与 `modeCount` 列表）。

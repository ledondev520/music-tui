# Design

- `cliArgs` 增加 `renamePlaylist`、`renameTo`、`deletePlaylist`。flag 注册：`--rename-playlist`（String）、`--rename-to`（String）、`--delete-playlist`（String）；使用 `flagProvided` 判定显式提供。
- 校验顺序：`--rename-to` 非空或显式提供但 `--rename-playlist` 未显式提供 → 参数错误 `--rename-to requires --rename-playlist`；`--rename-playlist` 显式提供但旧名或新名为空白 → 参数错误；`--delete-playlist` 显式提供但名称为空白 → 参数错误；任何两个一次性模式同时提供 → 现有 `modeCount+legacyCount > 1` 判定，新增计数项 `renameSet`（`--rename-playlist` 或 `--rename-to` 视为一个模式）、`deleteSet`。错误消息：`--rename-playlist cannot be combined with other modes` / `--delete-playlist cannot be combined with other modes`。
- `runRenamePlaylist(st, oldName, newName, stdout, stderr) int`：用现有按名称查找逻辑（与 `runExportPlaylist` 相同的解析：`favorites` 或本地化收藏名映射收藏 ID；直接 `st.GetPlaylistByName(oldName)`，若返回错误/未找到尝试收藏名解析）。核对 `runExportPlaylist` 的实现来复用（可抽出 `lookupPlaylistByName(st, name)` 助手）。拒绝 `FavoritesPlaylistID`：`music-tui: cannot rename the built-in favorites playlist` 退出 1。目标重名：`st.RenamePlaylist` 不校验重名——设计：先 `st.GetPlaylistByName(newName)`，若存在且不是自身则报错 `playlist "<new>" already exists` 退出 1；否则调用 `st.RenamePlaylist(id, newName)`，成功打印 `Renamed %s to %s`。
- `runDeletePlaylist(st, name, stdout, stderr) int`：查找同上；拒绝收藏；`st.DeletePlaylist(id)`；打印 `Deleted playlist %s`（使用实际歌单名）。
- 说明：`RenamePlaylist` 是否允许与现有重名？TUI 重命名已有行为——核对 `cmdRenamePlaylist` / `RenamePlaylist` 是否自动去重或报错，保持 CLI 与 TUI 一致（若 TUI 允许重名则 CLI 同样允许，不新增检查）。设计阶段先读 `internal/tui/actions_playlist.go` 中重命名处理与 `RenamePlaylist` 调用。
- 帮助文本三行新增；README 功能表 `--export-playlist` 括号部分追加 `--rename-playlist`/`--delete-playlist`。

## Verification

- `cmd/music-tui/main_test.go`：解析/帮助/冲突/空白参数；重命名成功（store 中名称变化）、收藏拒绝、缺失与目标重名；删除成功（歌单及关联消失）、收藏拒绝、缺失；不启动 TUI 不可直接测，沿用现有模式。
- 全套门禁。

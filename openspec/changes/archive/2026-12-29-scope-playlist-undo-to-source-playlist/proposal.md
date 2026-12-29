## Why

`undoRemove` 记录被移除曲目所属的 `playlistID`，但 `playlist.undo` 的处理只检查过期时间，不检查当前打开的歌单。用户在 5 秒内于歌单 A 移除曲目、返回列表并打开歌单 B 后按 `u`，命令会把曲目插入歌单 A——在当前歌单 B 视图里看不到任何变化却提示「已恢复」，且悄悄修改了用户已离开的歌单。

## What Changes

- `actionPlaylistUndo` 增加来源歌单校验：若撤销记录的歌单 ID 与当前打开的歌单不一致，SHALL 不执行恢复，清除撤销记录并提示撤销已过期。
- 新增测试：在歌单 A 移除后切到歌单 B 按 `u` 不发出恢复命令、B 不变、提示过期；切回 A 且仍在窗口内则不再可撤销（记录已清除）。
- 更新 `playlist-management` 规格，补充撤销记录按来源歌单隔离的场景。

## Capabilities

- `playlist-management`：移除撤销只作用于移除发生时的歌单。

## Impact

- 文件：`internal/tui/context_playlist.go`、测试文件。
- 不受影响：同一歌单内 5 秒撤销、过期提示、放弃后不恢复。

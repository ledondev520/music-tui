# Proposal: undo-playlist-delete

## Why

删除歌单是不可逆的破坏性操作：确认删除后歌单及其曲目顺序、在列表中的位置立即从数据库移除，误删只能手工重建。成熟音乐应用在删除歌单后提供短时撤销入口；队列移除/清空与歌单移除曲目已有 5 秒撤销的模式（`queue.undo_clear`、`playlist.undo`），歌单删除缺少同等保护。

## What Changes

- `Store.DeletePlaylist` 新增返回被删歌单的完整快照（名称、收藏标记、手动顺序、曲目 ID 顺序）；新增 `Store.RestorePlaylist(snapshot)` 在同一事务内重建歌单行（保留原 ID）与全部曲目关联，位置非法时夹紧。
- TUI 删除确认后记录 5 秒撤销快照；歌单列表层按 `u`（新增动作 `playlist.undo_delete`，绑定 `u`）在窗口内恢复被删歌单（含名称、曲目顺序与列表顺序），并显示本地化恢复提示；超时、无快照或歌单列表已被改动（又删除了其他歌单/重建同名 ID）时提示撤销已过期且不写库。
- 规格：修改 `playlist-management` 删除相关需求并新增「撤销删除歌单」需求；`keybinding-system` 新增 `playlist.undo_delete` 键位需求。

### Non-Goals

- 不改变删除确认浮层的交互与文案，不支持跨重启撤销。
- 不修改内置收藏歌单的删除保护与版本号。

## Capabilities

- `playlist-management`（删除歌单后可撤销）
- `keybinding-system`（歌单列表 `u` 绑定）

## Impact

- `internal/store/playlist.go`、`internal/tui/state.go`、`actions_playlist.go`、`keys_playlist.go`、`keymap.go`、`i18n.go`、`update.go`。
- README 生成的键位表与帮助浮层文案。

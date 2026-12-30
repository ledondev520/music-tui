# Proposal: undo-playlist-list-reorder

## Why

歌单列表层的 `J`/`K` 立即持久化改变歌单顺序，误触后没有恢复手段；同层的删除已有 5 秒 `u` 撤销（`playlist.undo_delete`）。歌单列表顺序是用户手工整理的结果，移动后也应能一键撤销，与删除撤销保持一致的心智模型。

## What Changes

- 歌单列表层 `u`（`playlist.undo_delete`，5 秒窗口）的范围扩展为「撤销删除或移动」：除恢复最近删除的歌单外，还可把最近一次 `J`/`K` 移动撤回到移动前的完整歌单顺序（持久化，光标回到被移动的歌单）；两种快照共用同一槽位，最新操作覆盖旧快照。
- 移动后的歌单列表若又被其他操作改变（再次移动、删除、新建、导入、复制、重命名不改变顺序则不影响），`u` 不再恢复并提示撤销已过期；超时或无记录时同样提示。
- 规格：`playlist-management` 的「撤销删除歌单」改为「撤销歌单列表操作」，复制原需求与全部场景并新增移动撤销场景；`keybinding-system` 的 `playlist.undo_delete` 帮助描述更新。

## Capabilities

- `playlist-management`

## Impact

- `internal/tui/state.go`、`keys_playlist.go`、`actions_playlist.go`、`i18n.go`；帮助 golden 与 README 键位表刷新。

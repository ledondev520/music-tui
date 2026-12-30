# Proposal: undo-playlist-track-move

## Why

歌单曲目层的 `J`/`K` 单步移动立即持久化但无法撤销；同层移除、`S` 随机重排与 `o` 排序都已在 5 秒内可用 `u`（`playlist.undo`）恢复。移动是最常用的歌单整理操作，误触后应可一键还原，与其他歌单曲目操作共享同一撤销槽位。

## What Changes

- 歌单曲目层 `u`（`playlist.undo`，5 秒窗口）扩展：除移除、随机重排、排序外，还可把最近一次 `J`/`K` 移动撤回到移动前的完整歌单顺序并持久化，光标回到被移动的曲目并显示顺序恢复提示。
- 越界移动（首项上移、末项下移）不改变顺序也不覆盖已有快照；移动后的歌单若又被其他操作改变（再次移动、移除、重排或排序），`u` 不再恢复并提示撤销已过期。
- 规格：`playlist-management` 的「撤销移除」需求扩展为同时覆盖移动撤销并新增场景。

## Capabilities

- `playlist-management`

## Impact

- `internal/tui/context_playlist.go`；新增 `playlist_move_undo_test.go`。

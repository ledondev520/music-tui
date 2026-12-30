# Proposal: undo-playlist-sort-shuffle

## Why

歌单曲目层级支持移除撤销（`u`，`playlist.undo`，5 秒），但 `S`（随机重排）与 `o`（按字段排序）会立即持久化覆盖整个歌单顺序且不可撤销，误触后只能手工恢复。队列与最近播放的其他破坏性顺序操作都已有 5 秒撤销，歌单重排/排序应保持一致。

## What Changes

- `playlist.undo`（`u`）的范围扩展：除最近一次移除曲目外，还可撤销 5 秒内最近一次 `playlist.shuffle` 或 `playlist.sort`，把歌单恢复为操作前的完整曲目顺序（持久化）并把光标放回原曲目；操作按最新一次快照生效，彼此覆盖。
- 排序/重排后若歌单曲目集合或顺序又被其他操作改变（增删、移动、再次排序/重排），`u` 不再恢复并提示撤销已过期；快速连续排序后撤销回到最近一次排序之前的状态。
- 规格：`playlist-management` 的「撤销移除」需求改为覆盖移除、重排与排序并新增场景。

### Non-Goals

- 不撤销 `playlist.move_down`/`move_up` 单步移动（可由反向键恢复）；不改变 `playlist.sort` 的循环语义或持久化格式。

## Capabilities

- `playlist-management`

## Impact

- `internal/tui/state.go`、`context_playlist.go`、`actions_playlist.go`、`update.go`。

# Proposal: persist-play-queue

## Why

上一轮已把本地曲库排序持久化，但临时播放队列（作者按 `e` / `E` 加入、队列浮层调整的曲目）退出即清空。用户为了切歌先「下一首播放」几首，重启后会丢失这些安排。成熟播放器（mpv、foobar2000、ncmpcpp）会恢复未播完的播放队列。把队列会话化保存：退出时保存剩余队列，启动时恢复并跳过已不存在的曲目。

## What Changes

- 队列持久化：退出/清理会话时把 `a.ids` 以 JSON 数组写入设置表新键 `queue_ids`（空队列写入空串覆盖旧值）；启动时从 `SessionState.QueueIDs` 恢复（同一曲目去重，最多保留 200 条）。
- 恢复时只保留仍存在于当前曲库的曲目 ID（跳过已删除/缺失），队列光标重置到 0；恢复后的队列不触发播放、不改变当前曲目。
- 队列消费（自然播完、`playback.next`、`queue.play_selected`）、移除、清空全部继续只影响内存队列，下次退出时以最新内存队列覆盖保存。
- 规格更新：`playback-queue` 的「队列生命周期」由“不写入数据库、退出清空”改为“退出保存、启动恢复、缺失曲目跳过”；`settings-session` 会话持久化/恢复补充队列字段。
- 文档：README 数据存储与功能表补充队列持久化说明。

### Non-Goals

- 不持久化队列光标位置与当前播放位置（播放位置仍是 `last_position_ms`）。
- 不新增队列容量上限设置，不引入独立数据库表（沿用 settings 表 JSON 值）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-queue`: 队列生命周期改为跨重启持久化并恢复。
- `settings-session`: 会话持久化/恢复包含队列。

## Impact

- `internal/store/settings_keys.go`: 新增 `KeyQueueIDs` 常量。
- `internal/tui/state.go`: `SessionState.QueueIDs []string`。
- `cmd/music-tui/main.go`: `loadSession` 读取 `queue_ids` 并解析为 `QueueIDs`。
- `internal/tui/app.go`: `saveSession` 序列化 `a.ids` 写入 `queue_ids`。
- `internal/tui/new_app.go`: 启动时把 `sess.QueueIDs` 中仍在 `tracks` 的 ID 恢复到 `QueueState.ids`（去重、保序）。
- 新增/修改测试：`cmd/music-tui/main_test.go`、`internal/tui/queue_persist_test.go`；新增/更新 CHANGELOG 与 README。

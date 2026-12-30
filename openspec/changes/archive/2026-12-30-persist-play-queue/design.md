# Design

## 存储格式与键

- 新增设置键 `store.KeyQueueIDs = "queue_ids"`；值为曲目 ID 的 JSON 数组字符串（如 `["id1","id2"]`），空队列保存空字符串。
- 用 JSON 而非分隔符，避免 ID 中含分隔字符导致解析歧义；`encoding/json` 为标准库，store 层无需改动。
- 保存发生在既有 `saveSession()`（退出确认/正常退出/Cleanup 回退），与其它会话状态同一事务写入。队列每次变更后不单独写库，减少磁盘写；异常退出与既有其它会话状态一样以 Cleanup 的最后一次保存为准。

## 启动恢复

- `SessionState` 增加 `QueueIDs []string`；`cmd/music-tui` 的 `loadSession` 解析 `queue_ids`，无法解析时按空队列处理（不报错）。
- `NewApp` 在组装 `App` 后调用 `restoreQueue(sess)`：按顺序把 ID 去重（最多 `PlaylistQueueRestoreLimit = 200` 条？不引入新常量，直接遍历去重即可，队列自身由用户操作控制长度）；跳过 `trackPos(id) < 0` 的曲目。恢复只填充 `a.ids`，不触碰 `a.cursor`、`currentTrack` 与播放器。
- 曲目排序/过滤不影响队列恢复，因为队列保存的是 ID。

## 交互与一致

- 队列浮层打开时 `clampQueueCursor` 与 `keepQueueCursorVisible` 已有行为不变；恢复后光标为 0。
- `queue_ids` 持久化后，`退出不持久化` 场景被替换为 `退出后恢复队列` 与 `缺失曲目跳过`。

## 文档职责

- 行为契约写 `openspec/specs/playback-queue` 与 `settings-session`。
- README「数据存储」表与功能表更新；`ARCHITECTURE.md` 第 4 节持久化说明中“播放队列不落库”改为“播放队列以 `queue_ids` JSON 保存在 settings 表，启动时跳过缺失曲目”。

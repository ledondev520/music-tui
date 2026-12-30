# Design

- 新增三个 ActionID，均只在 `scopeGroup` 绑定；与 `playlist.list` 的 `P`/`I`/`H` 互不冲突（不同作用域）。
- 队列入队沿用 `queue.go` 的去重与瞬态提示；把入队逻辑泛化为按 ID 列表入队（复用 `enqueue` 与既有本地化状态文案），组内 ID 直接来自 `activeGroups()`，跳过库中不存在的 ID。
- 整组播放调用 `enterGroup()` 进入该组曲目列表（已应用 drilldown + 格式偏好 + 当前排序），随后播放首项；空组或无匹配曲目时无操作。
- 选中的组为 `activeGroups()[groupCursor]`，与 `Enter` 一致；组名使用 `groupTitle` 供本地化提示。

## 验证

- 新增 `internal/tui/group_queue_play_test.go` 覆盖追加、下一首、去重、空/已全部入队状态、播放进入组并开始首项、键位与 README。
- 刷新 help goldens 与 README 键位表；全套门禁。

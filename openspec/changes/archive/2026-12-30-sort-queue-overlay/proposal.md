# Proposal: sort-queue-overlay

## Why

队列面板已经支持 `S` 随机重排与 `u` 撤销，但缺少按字段排序入口：队列较长时用户想按标题/艺术家/时长/格式重新整理；本地曲库（`o`）与歌单曲目层（`o`）都已具备统一的排序循环语义（艺术家/专辑、标题、专辑、年份、时长、格式、最近添加）。队列本身就是有序列表，且刚在 365 轮给移动接入了 `u` 撤销，按字段排序后同样应可撤销。

## What Changes

- 队列浮层作用域（`overlay.queue`）新增动作 `queue.sort`，绑定 `o`：按与本地曲库相同的循环顺序（`library.NextSortOrder`）对队列中仍在曲库的条目排序；缺失曲目条目保持原位置（类似随机重排「缺失条目保留原位参与」需核对——这里缺失条目无法取字段，设计：缺失条目保持在队列中的原索引位置，其余条目按排序结果依次填入可用位置）；排序前若过滤生效先清除过滤；光标复位到首行；状态栏显示本地化排序名称（`sort_status` 复用）。
- 5 秒内 `u`（`queue.undo_clear`）可撤销最近一次队列排序（新增快照类型 `undoQueueSortOp`，以 `expected` 校验队列未被其他操作改变，恢复原顺序与光标）。
- 规格：`playback-queue` 的「队列面板」与「队列随机重排」邻近新增「队列按字段排序」需求；`keybinding-system` 新增队列排序键位需求。

## Capabilities

- `playback-queue`
- `keybinding-system`

## Impact

- `internal/tui/keymap.go`（ActionID、绑定 `o`、i18n 描述）、`queue.go`（`actionQueueSort` 处理与快照）、`state.go`（`undoQueueSortOp`）、`i18n.go`；帮助 golden 与 README 键位表刷新；新增 `queue_sort_test.go`。

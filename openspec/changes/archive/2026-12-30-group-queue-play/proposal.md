# Proposal: group-queue-play

## Why

分组视图（专辑 / 艺术家）只能按 `Enter` 下钻到曲目列表逐首操作；歌单列表已支持整单播放（`P`）与整单入队（`I`/`H`），但用户想“把这张专辑 / 这位艺术家整组加入队列”或“立即从头播放整组”时只能逐首 `e`/`E`。成熟音乐播放器在专辑/艺术家层级直接提供整组队列与播放操作。

## What Changes

- 分组视图（scopeGroup）新增按键：`I`（`library.queue_group_append`）把选中组内全部曲目按组内顺序追加到队尾；`H`（`library.queue_group_play_next`）按组内顺序插到队首；`P`（`library.play_group`）进入该组曲目列表并从首项开始播放。
- 入队复用队列去重与本地化状态提示；已在队列中的曲目跳过，全部已在队列时提示全部已在队列；整组播放遵守当前格式偏好与曲库排序。
- 规格：`library-browsing` 新增分组整组入队与播放需求；`keybinding-system` 新增分组视图键位需求。

### Non-Goals

- 不改变 `e`/`E` 在分组视图不解析的既有约束，不修改组内曲目顺序。
- 不新增数据库结构或版本号变更。

## Capabilities

- `library-browsing`
- `keybinding-system`

## Impact

- `internal/tui/keymap.go`、`i18n.go`、`groups.go`、`queue.go`。
- README 生成键位表与帮助 goldens。

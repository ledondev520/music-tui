# Proposal: add-queue-search

## Why

本地曲库、分组视图、歌单列表、歌单曲目层均已支持 `/` 实时搜索过滤，但播放队列浮层（`4`）在队列较长时仍只能逐行滚动。成熟播放器（ncmpcpp、cmus、foobar2000）的队列面板都支持按关键词过滤。为队列浮层增加按标题/艺术家过滤，保持各列表交互一致。

## What Changes

- 播放队列浮层支持 `/`（`library.search`）打开共享搜索输入框，按标题/艺术家（大小写不敏感子串）实时过滤显示行；过滤只隐藏不匹配的行，不修改 `a.ids` 本身与播放顺序。
- 过滤态下导航（`j`/`k`/`g`/`G`/`PgDn`/`PgUp`）移动的是显示行位置；移动后光标对应的真实队列下标直接用于 `queue.move_down`/`queue.move_up`/`queue.remove`/`queue.play_selected`（`J`/`K`/`x`/`Enter`）。
- 过滤态下队列浮层头部显示搜索输入行与输入态 footer（与曲目列表搜索头一致）；`Enter` 播放选中队列项并关闭浮层、保留过滤（重新打开浮层时过滤仍生效直到清除）；`Esc` 在输入态取消并清除过滤，输入关闭后若过滤仍生效则浮层头部显示过滤 chip，`Esc` 先清除过滤再关闭浮层（条件 `library.clear_filter` 绑定）。
- 无匹配结果时显示本地化空态（复用 `no_search_results` + `search_clear_hint` + `library.clear_filter` chip）。
- 队列变化（移除、清空、移动、消费）后过滤结果按最新队列重算并夹紧显示光标；队列清空时清除过滤。
- 键位注册表：`overlay.queue` 作用域加入 `library.search`（`/`）；`esc` 在 `overlay.queue` 中过滤可见时解析为 `library.clear_filter`（条件绑定在无条件 `queue.close` 之前）。
- 规格：`playback-queue` 新增队列过滤需求，修改「队列面板」补过滤态导航与 chip；`keybinding-system` 新增队列浮层搜索绑定需求。

### Non-Goals

- 不改变队列自身顺序与持久化格式（`queue_ids` 仍保存完整队列）。
- 不提供队列排序；不支持前缀语法之外的新字段（过滤复用标题/艺术家子串）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-queue`: 队列浮层过滤。
- `keybinding-system`: 队列浮层搜索与清除过滤键位。

## Impact

- `internal/tui/state.go`: `QueueState` 增加 `qFiltered []int`（显示行 → 真实队列下标）与 `qQuery string`。
- `internal/tui/queue.go`: 新增 `queueViewLen`/`queueIndexOf`/`queueIDAt`/`applyQueueFilter`/`clearQueueFilter`/`queueFilterVisible`；`handleQueueAction` 的导航与操作改为显示映射。
- `internal/tui/keys_search.go`/`keys.go`/`update.go`: `queueSearchScope()` 与 `handleQueueSearchAction`；`forwardToInput` 与 `overlaySearch` 转发分支识别队列过滤；`globalAction(actionSearch)` 队列分支。
- `internal/tui/keymap.go`: `library.search` 作用域加入 `overlay.queue`；条件 `library.clear_filter` 绑定。
- `internal/tui/render_overlays.go`: `renderQueueOverlay` 搜索头、过滤 chip、空态与显示窗口。
- 测试：新增 `internal/tui/queue_search_test.go`；刷新 `help.golden` 与 profile 快照；README 生成表、CHANGELOG。

# Proposal: queue-shuffle-order

## Why

播放队列浮层已有逐行移动（`J`/`K`）、移除/清空与保存为歌单，但队列很长时手工调整顺序低效；歌单曲目层级已有随机重排（`S`）。成熟播放器在队列视图提供“打乱队列顺序”操作，并允许撤销最近一次顺序调整。

## What Changes

- 队列浮层新增 `S`（`queue.shuffle`）：把当前未播放队列的曲目顺序随机打乱（Fisher-Yates，使用包级 `rand` 可注入随机源），过滤生效时 SHALL 先清除过滤；曲目集合与队列长度保持不变，已入队且缺失的条目原样保留；队列不超过 1 项时无操作；完成后光标复位到首行并显示本地化瞬态提示（2 秒自动清除）。
- 打乱 SHALL 记录 5 秒撤销快照（复用 `queue.undo_clear` 的 `u`）：在窗口内且队列顺序未再改动时触发 `u` 恢复打乱前的顺序与光标；超时或队列已变则提示撤销已过期。
- 规格：`playback-queue` 新增「队列随机重排」需求并修改「队列面板」中撤销说明；`keybinding-system` 新增 `queue.shuffle` 键位需求。

### Non-Goals

- 不改变当前播放曲目、播放模式或随机播放模式的洗牌序列。
- 不修改版本号与数据库 schema。

## Capabilities

- `playback-queue`
- `keybinding-system`

## Impact

- `internal/tui/keymap.go`、`i18n.go`、`state.go`、`queue.go`。
- README 键位表与 help goldens。

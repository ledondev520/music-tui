# 收听统计组行跳到正在播放与整组移除播放日志

## Why

收听统计浮层的光标已覆盖 Top tracks、Top artists、Top albums 与 Top genres 组行，但 `c`（跳到正在播放）只会在最常播放曲目里查找，`x`（移除播放日志）也只作用于最常播放曲目。当正在播放的曲目不在 Top tracks 时（例如只播放过一次或已被移除曲目）`c` 直接提示不在列表，即使它属于可见的艺术家/专辑/曲风组行；想从常听艺术家/专辑/曲风的统计里清除某个组的全部播放日志也只能逐条曲目操作。

## What Changes

- 收听统计浮层 `c`（`nav.jump_playing`）：先在 Top tracks 中定位正在播放曲目；若不在 Top tracks，则依次查找包含该曲目的 Top artists、Top albums 或 Top genres 组行，把光标移到匹配的第一个组行并滚动到可见位置；仍无法匹配时保持现有「当前播放曲目不在当前列表中」提示且光标不变。
- `x`（`listening_stats.remove_playlog`）在组行上移除该组全部已加载曲目的播放日志行（确认该组至少有一条已加载日志），只重算一次统计并保留 5 秒 `u` 撤销；状态栏提示组标签与移除条数；无日志时无操作。Top tracks 行保持单曲行为。

## Capabilities

- `playback-history`：收听统计浮层 `c` 与 `x` 对组行的行为。

## Impact

- 代码：`internal/tui/listening_stats.go`。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals

- 不改变聚合算法、其他浮层或 CLI；不新增键位。

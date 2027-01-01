# 重复曲目报告整组收藏切换

## Why

重复曲目报告浮层（`7`）的 `e` / `E` 对整组曲目入队、`w` / `W` 对整组导出，但 `L` 只切换最佳成员曲目的收藏；用户想把一组重复曲目全部移出收藏或全部加入收藏时，只能逐组展开手动处理。收听统计浮层已支持组行整组收藏切换（任一成员已收藏则移出全部已收藏成员，否则加入全部未收藏成员），重复报告整组收藏可复用相同语义。

## What Changes

- 重复曲目报告浮层 `L`（`library.like`）改为对光标所在重复组的全部成员切换收藏：组内任一成员在 Favorites 中则移除该组全部已收藏成员，否则把该组全部未收藏成员加入收藏；`favoritesGroupChangedMsg` 统一刷新收藏标记并显示状态栏提示。`c` 跳到正在播放组、`a` / `i` 仍作用于最佳成员保持不变。
- 收藏集合未加载 / 成员均无收藏时行为与其它浮层整组收藏一致。

## Capabilities

- `playback-history`：重复曲目报告浮层整组收藏语义。

## Impact

- 代码：`internal/tui/duplicates.go`、`internal/tui/keys.go`（`likeTarget` / `globalAction` 分支）、`internal/tui/update.go`（复用 `favoritesGroupChangedMsg`）。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals

- 不改动重复分组判定、播放/入队/导出行为；不新增键位。

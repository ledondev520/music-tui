## Why

帮助与曲目信息浮层的 footer 区有三行（空行、footer chip 行、关闭提示行），而队列浮层只有两行。整页滚动（`PgDn/PgUp`、`Ctrl+D/Ctrl+U`）使用固定按两行 hint 计算的 `overlayBodyAvail()`，在帮助与信息浮层上会比实际可见正文多滚一行，导致滚动后可能跳过一行歌词/帮助条目。

## What Changes

- 浮层正文可见高度按实际 hint 行数计算：帮助与信息浮层整页滚动的步长等于其实际可见正文行数（比按两行计算少 1），队列浮层保持不变。

## Capabilities

- `keybinding-system`（修改）

## Impact

- 影响 `internal/tui/render_overlays.go` 与 `internal/tui/keys_overlays.go` 的滚动步长计算、相关测试与 `keybinding-system` 规格。

## Non-Goals

- 不改变浮层渲染布局（golden 快照不变）。
- 不改变队列浮层翻页步长。

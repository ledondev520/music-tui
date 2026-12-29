## Why

曲目信息浮层在 Albums / Artists 分组视图已能展示选中分组第一首曲目的元数据，`playback-control` 规格也新增了“分组视图查看选中分组信息”场景；但键位注册表把 `library.track_info` 绑定在 Local 曲目列表与歌单曲目层级，分组视图按 `i` 无动作、帮助与 README 也不显示该绑定，导致该场景无法通过键位触达，且 `keybinding-system` 的“分组视图不继承曲目层动作”仍把 `i` 列为禁止解析，两份规格互相冲突。

## What Changes

- 在 `group` scope 绑定 `library.track_info`（`i`），与 `library.like` 一样对选中分组生效（展示选中分组第一首曲目的信息）；只读的信息查看不会修改隐藏的平铺光标。
- 修订 `keybinding-system` 的“分组视图不继承曲目层动作”：禁止列表改为 `a`、`e`、`E`，允许 `i` 并补充对应场景。

## Capabilities

- `keybinding-system`（修改）
- `playback-control`（无需修改，保留既有规格）

## Impact

- 影响 `internal/tui/keymap.go` 注册表、分组视图键位审计测试、帮助浮层与 README 生成表。

## Non-Goals

- 不在分组视图开放 `a`、`e`、`E` 等会修改队列或其他状态的曲目层动作。

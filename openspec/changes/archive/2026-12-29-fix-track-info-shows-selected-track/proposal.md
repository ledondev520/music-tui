## Why

曲目信息浮层按 `library.track_info` 打开时，当前实现优先显示正在播放曲目（`currentTrack`），只有当没有播放曲目时才回退到光标曲目；且回退只读取 Local 列表光标，在歌单曲目层级与分组视图中会显示错误的曲目。规格要求该浮层展示“选中曲目”的完整元数据：用户选中另一首曲目按 `i` 时却看到正在播放的另一首歌的信息。

## What Changes

- 曲目信息浮层改为展示当前视图的选中曲目：Local 曲目列表使用列表光标，歌单曲目层级使用歌单光标，Albums / Artists 分组视图使用选中分组的第一首曲目；仅在没有任何选中曲目时回退到正在播放曲目。

## Capabilities

- `playback-control`（修改）

## Impact

- 仅影响 `internal/tui/render_overlays.go` 的信息浮层目标选择与 `playback-control` 规格。

## Non-Goals

- 不改变 `library.like` 的目标选择规则。
- 不改变浮层布局与字段集合。

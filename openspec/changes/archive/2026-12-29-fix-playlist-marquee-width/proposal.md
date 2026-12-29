## Why

歌单列表选中行的跑马灯宽度在 `tickMarquees` 中使用硬编码的右列宽度 8（`plRightColW = 8`），而 `renderPlaylistListLevel` 使用缓存的 `plListMaxColW`（由 `refreshPlListMaxColW` 计算，最小 4，但像 `"1234 tracks"` / `"1234 首"` 这类多位数计数会超过 8）。当最大计数列宽超过 8 时，跑马灯按 8 列计算可滚动宽度，而渲染只给中间列 `innerW - 2 - rightColW` 列，导致选中歌单名被截掉尾部或滚动窗口偏宽，长名称显示不完整/溢出。

## What Changes

- `tickMarquees` 中歌单列表跑马灯的右列宽度改用 `a.plListMaxColW`（与渲染同一缓存，低于 4 时按 4 处理），不再使用硬编码 8。
- 新增测试：计数列宽超过 8 时 `tickMarquees` 与渲染使用同一中间列宽度（跑马灯能滚动到显示完整名称）；常规宽度行为保持。
- 更新 `playlist-management` 规格，补充歌单列表跑马灯宽度与计数列一致的场景。

## Capabilities

- `playlist-management`：歌单列表选中行跑马灯宽度与渲染的计数列宽一致。

## Impact

- 文件：`internal/tui/render_cache.go`、测试文件。
- 不受影响：歌单列表渲染、计数列宽缓存本身、曲目列表与播放器跑马灯。

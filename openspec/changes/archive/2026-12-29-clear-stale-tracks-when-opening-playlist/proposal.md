## Why

在歌单列表层按 Enter 打开歌单时，界面立即进入歌单曲目层级并异步加载曲目，但 `plTracks` 仍保留上一次打开歌单的曲目；加载完成前渲染出的是上一个歌单的曲目列表，且选中行跑马灯也沿用旧曲目文本，用户会短暂看到错误内容。

## What Changes

- 打开歌单时先清空当前缓存的歌单曲目与选中行文本，再异步加载目标歌单曲目，加载完成前显示空列表状态。

## Capabilities

- `playlist-management`（修改）

## Impact

- 仅影响 `internal/tui` 歌单列表打开动作与 `playlist-management` 规格。

## Non-Goals

- 不改变后台重载（如收藏变化、重扫）期间的列表保持策略。
- 不新增加载中提示文案。

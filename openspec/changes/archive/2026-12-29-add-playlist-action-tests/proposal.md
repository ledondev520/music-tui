# Proposal

## Why

`actions_playlist.go` 的 `cmdToggleFavorite`、`cmdCheckFavorite`、`cmdPlayPlaylist`、`shellSplit` 等行为函数无单测；这些逻辑对应 `playlist-management` 与 `playback-control` 的收藏/歌单播放语义。

## What Changes

- 新增测试覆盖收藏切换往返、收藏查询、空歌单播放错误、越界起始位置回落 0、`shellSplit` 引号/空白解析。
- 不修改生产代码。

## Capabilities

无（仅补测试）。

## Impact

- 仅测试文件。

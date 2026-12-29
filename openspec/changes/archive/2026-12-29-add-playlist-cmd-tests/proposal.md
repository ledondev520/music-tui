# Proposal

## Why

`actions_playlist.go` 的 `cmdLoadPlaylistTracks`、`cmdCreatePlaylist`、`cmdDeletePlaylist`、`cmdRenamePlaylist` 及 `actions_chip.go` 的 `chip8CacheKey` 无单测（覆盖率 0%）；它们对应 `playlist-management` 规格的创建/重命名/删除与 8-bit 缓存命名语义。

## What Changes

- 新增测试覆盖歌单加载/创建/删除/重命名消息返回与成功文案；`chip8CacheKey` 的稳定长度与路径区分。
- 不改生产代码。

## Capabilities

无（仅补测试）。

## Impact

- 仅测试文件。

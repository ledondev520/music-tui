# Proposal

## Why

`internal/store` 覆盖率 64%，播放列表 CRUD 与排序边界（空列表、首项上移、末项下移、重复插入、孤儿曲目跳过、删除清理关联）缺乏回归测试；这些行为与 `playlist-management` 规格对应，改动时容易被静默破坏。

## What Changes

- 在 `internal/store/playlist_test.go` 补表驱动测试：DeletePlaylist 清理关联、RenamePlaylist、RemoveTrackFromPlaylist、IsTrackInPlaylist、MoveTrack 边界（首/末/未知 ID）、InsertTrackAt 重复/负位置、GetPlaylistTracks 跳过孤儿曲目。
- 不改任何生产代码。

## Capabilities

无（仅补测试）。

## Impact

- 仅 `internal/store/playlist_test.go`。

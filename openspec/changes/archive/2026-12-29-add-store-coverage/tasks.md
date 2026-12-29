# Tasks

## 1. 补测试

- [x] 1.1 读现有 playlist_test.go 辅助并补 Delete/Rename/Remove/IsTrackInPlaylist 测试
- [x] 1.2 补 MoveTrack 边界、InsertTrackAt 重复/负位置、GetPlaylistTracks 跳过孤儿曲目

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go test -race`（排除 audio）
- [x] 2.2 `openspec validate add-store-coverage --strict`

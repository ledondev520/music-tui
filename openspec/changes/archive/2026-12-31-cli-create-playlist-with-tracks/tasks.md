## 1. Implementation
- [x] 1.1 `cmd/music-tui/main.go`：`runCreatePlaylist` 增加 `paths []string` 参数与预置曲目逻辑；`--track` 校验允许 `--create-playlist`；help 文案更新；dispatch 传参
- [x] 1.2 测试：`cmd/music-tui/main_create_playlist_tracks_test.go`（parse: `--create-playlist X --track a --track b` 通过、单独 `--track` 仍拒、`--create-playlist` + `--playlist-add` 拒；run: 无 track 输出不变、带 track 写入与摘要、重复路径去重、未知路径不创建、重名后缀、favorites 拒绝）
- [x] 1.3 README Playlists 表 `--create-playlist`/`--track` 描述更新
## 2. Verification
- [x] 2.1 全套门禁（gofmt, go generate, build, vet, test, race, golangci-lint）
- [x] 2.2 CHANGELOG、openspec archive、validate --all --strict

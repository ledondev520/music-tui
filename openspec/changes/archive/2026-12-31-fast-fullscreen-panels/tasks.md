## 1. Implementation
- [x] 1.1 `internal/tui/render_player_full.go` + `render.go`：`renderFullPlayerBlock`、`renderFullLyricsBlock`、`renderFullscreen` 使用 `panelBlock` 与 `joinPanelBlocks`、`App` 字段复用
- [x] 1.2 新增 `internal/tui/full_player_panel_block_test.go`：快/慢帧逐字节等价（有歌词/无歌词/无曲目/窄宽度/Ascii/TrueColor），覆盖率断言；基准对比
## 2. Verification
- [x] 2.1 全套门禁（gofmt, go generate, build, vet, test, race, golangci-lint）
- [x] 2.2 CHANGELOG、openspec archive、validate --all --strict

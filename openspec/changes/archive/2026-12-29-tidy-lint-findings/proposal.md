## Why

`golangci-lint run ./...` 报告 10 个问题（errcheck / staticcheck / unused），均为既有代码质量债务，不涉及行为变化。

## What Changes

- `cmd/music-tui/main.go`：`fs.Usage` 改为一次 `io.WriteString` 并显式忽略错误。
- `internal/tui/render_lyrics.go`：删除未使用的 `lyricBrowseDecW` 常量（其注释已过时，渲染按图标实际宽度计算）。
- `internal/tui/keymap_display.go`：`sb.WriteString(fmt.Sprintf(...))` 改为 `fmt.Fprintf(&sb, ...)`。
- 测试：`internal/lyrics/lrc_test.go` 传 `context.Background()` 替代 nil；`actions_playlist_test.go` 去掉空分支并断言返回 `noopMsg`。

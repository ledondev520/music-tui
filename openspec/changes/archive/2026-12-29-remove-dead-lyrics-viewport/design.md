## Context

全仓库 `lyricsVP` 仅出现 4 处（字段声明、两处尺寸赋值、一处消息分支），没有任何读取方；全屏歌词滚动由 `renderLyricsScroll(innerW, lyricsH)` 计算窗口并在 `Update` 的 tick 中驱动。`viewport.Model` 也没有被 `tea.Cmd` 返回过。

## Decisions

- 直接删除字段与相关分支、导入；保留 `bubbles/viewport` 在 `go.mod` 的传递性（无需 `go mod tidy`，其它依赖仍可能需要）。
- 运行 `go generate ./...` 确认 README 未变化。

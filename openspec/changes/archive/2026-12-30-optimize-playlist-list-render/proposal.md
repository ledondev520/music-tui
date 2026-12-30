# Proposal: optimize-playlist-list-render

## Why

`BenchmarkRenderPlaylistListLevel` 约 13–15 µs/op、126 allocs/op、7.3 KB/op，是视图渲染基准里分配最多的一项。pprof 显示约 74% 的对象分配来自 `renderPlaylistListLevel` 每行先写入临时 `strings.Builder` 并 `Reset()`（`Reset` 丢弃容量导致每行重新从零扩容）再拷贝到面板 builder，另有约 21% 来自 `writeFitWidthLeftRow` 在计数列被窄宽度截断时的 `string(p)`/`fitWidthLeft` 分配。渲染是每帧热路径，值得消除这些纯实现开销，行为与输出字节保持不变。

## What Changes

- `renderPlaylistListLevel`：在 TrueColor 与 Ascii（无 SGR/纯文本）路径下把每行直接写入面板 `sb`，不再经临时 builder 与二次拷贝；其他颜色配置保留原有临时 builder 回退路径。输出逐字节一致。
- `writeFitWidthLeftRow`：当计数文本超宽且为可打印 ASCII 时直接向 builder 写入截断前缀与省略号，不再分配中间 `string`；非 ASCII 仍走原 `fitWidthLeft` 路径。
- 纯实现优化、无行为变化（`skip_specs: true`）；基准记录前后数据；CHANGELOG。

### Non-Goals

- 不改变歌单列表的布局、文案、颜色、对齐或截断规则。
- 不修改其他视图渲染函数。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- （无行为变更，纯实现优化）

## Impact

- `internal/tui/render_tab_playlist.go`：`renderPlaylistListLevel` 行写入路径。
- `internal/tui/render.go`：`writeFitWidthLeftRow` 截断分支。
- 测试：现有 golden、宽度与行测试；性能基准。

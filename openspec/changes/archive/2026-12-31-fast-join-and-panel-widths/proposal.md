# Proposal: 渲染热路径减少重复宽度测量

## Why

`BenchmarkViewNormal10K` 性能剖析显示 `strWidth` 占约 37% CPU，调用来自三处重复扫描：

1. `renderUnclippedWidthSafe` 在拼装帧后调用 `blockLinesWidth(tab/body, a.W)`，重新扫描刚生成的 tab 与 track-list 面板每一行。
2. `joinHorizontalTop` 把左侧面板和右侧 mini player 拼接时再扫两遍所有行宽。
3. mini player 依次执行 `centerBlock` → `renderPanelBorder`，后者 `measurePanelLinesInto` 又扫一遍同一内容。

这些块的行宽已在生成处可知，重复测量只是纯开销，输出字节完全一致。

## What Changes

- `renderSharedTrackList` 在 `renderPanelBorder` 成功走直接路径并确认内容每行宽度 ≤ innerW、补全后每行恰好 innerW 时，记录“块行宽已知”标记（per-frame 字段），供帧级快路径跳过 `blockLinesWidth`。
- `renderPanelBorder` 增加内部变体返回 `(string, bool)` 指示每行宽度是否恰好为 innerW；外层 `renderPanelBorder` 行为不变。
- `joinHorizontalTop` 增加调用方可见的宽度信息：左块固定宽 `innerW+2`（边框），右块同行数时直接按行拼接。
- mini player / mini lyrics：`centerBlock` 的逐行宽度传递（可行则免二次测量）与 `renderPanelBorder` 复用行宽。

## Capabilities

纯性能优化，行为与渲染输出逐字节不变；`skip_specs: true`。

## Impact

- 受影响文件：`internal/tui/render.go`、`internal/tui/render_tracklist_shared.go`、`internal/tui/render_player_mini.go`、`internal/tui/render_lyrics_mini.go`，以及新的性能对比测试。
- 不改任何规格、键位、CLI 或持久化。

# Tasks

## 1. 实现

- [x] 1.1 `renderPanelBorderSized` 返回行宽已知标记；`renderSharedTrackList` 与 `renderMiniPlayer`/`renderMiniLyrics` 使用并记录本帧标记。
- [x] 1.2 `renderNormalBody`/`renderUnclippedWidthSafe` 在左/右块宽度已知时跳过 `blockLinesWidth`（标记需同时确认 tab/status 宽度）。
- [x] 1.3 mini player / mini lyrics 的 `centerBlock`→`renderPanelBorder` 复用行宽（如可安全传递）。

## 2. 验证

- [x] 2.1 `go test ./internal/tui -run Golden -count=1` 字节一致；全套门禁。
- [x] 2.2 前后对比 `BenchmarkViewNormal10K` / `BenchmarkViewFullscreen10K`（-benchmem）。
- [x] 2.3 CHANGELOG；归档；`openspec validate --all --strict`。

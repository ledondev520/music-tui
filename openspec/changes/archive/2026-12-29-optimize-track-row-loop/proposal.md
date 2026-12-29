## Why

`renderSharedTrackList` 的每一可见行都重复做同一批与行无关或不必要的计算：每行调用一次 `a.trackRightColW(innerW, leftFixW)`；每行对中间列先 `truncate` 再 `padRight`，各自重新调用 `strWidth` 计算同一文本宽度（ASCII 以外还要走 `ansi.StringWidth` 的 grapheme 迭代）；右侧列同样 `padLeft(truncate(...))` 重复测量；`formatDuration` 每次经 `fmt.Sprintf` 分配。基准 `BenchmarkViewNormal10K` 约 1660+ allocs/帧。

## What Changes

- 把 `rightColW`/`midAvail` 计算提到行循环之外，每行只算一次。
- 新增 `fitWidth(s, w)` 辅助函数：一次宽度测量同时完成截断与补齐（右侧补空格），替代 `padRight(truncate(s, w), w)`；新增 `fitWidthLeft` 替代 `padLeft(truncate(s, w), w)`；曲目列表、分组列表与歌单列表的行渲染使用它们。
- `formatDuration` 改为不依赖 `fmt.Sprintf` 的直接格式化为 `mm:ss`（无额外临时字符串）。
- 新增 10K 曲库下 `renderSharedTrackList` 的逐字节等价测试与 `BenchmarkViewNormal10K` 前后对比。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`、`internal/tui/render_tracklist_shared.go`、`internal/tui/render_tab_groups.go`、`internal/tui/render_tab_playlist.go`
- 不受影响：渲染输出字节、golden 快照

## Why

歌单「添加曲目」面板的 `renderAddTrackResults` 在每个可见行循环内重复计算 `rightColW` 与 `midAvail`（只依赖 `innerW` 与缓存的 `trackRightColMaxW`），与上一轮对曲目列表的修复同源但遗漏了该面板。

## What Changes

- 把 `rightColW`/`midAvail` 的计算移到 `renderAddTrackResults` 行循环之外，每帧只算一次；并补一个 10K 曲库下该面板的基准测试断言。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render_tab_playlist.go`、`internal/tui/perf_bench_test.go`
- 不受影响：渲染输出

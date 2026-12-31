# Proposal: 主界面框架直出避免整帧重扫宽度

## Why

CPU profile 显示 `BenchmarkViewNormal10K` 约 40% 时间耗在 `strWidth`，其中最大头来自 `renderUnclippedWidthSafe`：除浮层与全屏外，正常界面用 `joinVerticalLeft` 拼接标签栏、主体与状态栏，即使三者已精确铺满 `a.W`（状态栏只在右侧留白）也会扫描所有行宽并复制补齐；随后 `clipToTerminal` 再把整帧每行重新量一遍宽度。实测 10k 曲库下框架每帧约 94µs，而可安全跳过的测量与复制占一大半。

## What Changes

- 正常界面（非浮层、非全屏）在满足以下条件时直接拼接并标记 `frameWidthSafe=true`：标签栏与主体每一行宽度都等于 `a.W`（`blockLinesWidth`），状态栏单行宽度不大于 `a.W`；状态栏右侧用空格补齐到 `a.W`。与全屏播放器已有的快速路径一致。
- 其余情形保持原逻辑（`joinVerticalLeft` + `clipToTerminal`），输出逐字节不变。

## Capabilities

- （无行为变更，跳过 spec delta；`.openspec.yaml` 设 `skip_specs: true`）

## Impact

- 仅 `internal/tui/render.go`；新增/调整性能测试与基准对比。

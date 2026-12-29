## Why

若干纯工具函数缺少行为测试（部分仅被 benchmark 间接调用）：

- `wrapText`（`render.go`）覆盖率 8.3%：长路径/长标题换行、`/` 与空格优先断点、CJK/emoji 宽度、`maxW<=0` 与首簇超宽；
- `formatPrefLabel` / `formatPrefKey` / `parseFormatPref`（`model.go`）覆盖率 40%–60%：四种偏好的显示文案、持久化键与反解析往返；
- `parseIconSet` / `iconSetDisplayLabel`（`model.go`）覆盖率 50%；
- `formatDuration` / `progressPct` / `visibleWindow` / `clampU8` / `parseHexStop` / `interpolateStops`（`render.go`）边界值。

## What Changes

- 新增 `internal/tui/utility_test.go` 覆盖上述纯函数与边界（空串、负值、越界、未知输入回退）；
- 覆盖 `wrapText` 的断点选择与宽字符不被切半。
- 不改生产代码。

## Impact

- 能力：无行为变化；`skip_specs: true`。
- 文件：新增 `internal/tui/utility_test.go`。

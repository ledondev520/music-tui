## Why

设置浮层每帧用 `ansiStyled` 逐个拼接标题、提示行、标签、值和活动行：
- 每个字段标签都构造 `label + strings.Repeat(" ", pad)` 再传 `settingsLabel` →
  `ansiStyled` 再拷贝一遍；5 个标签 + 5 个值 + 6 个固定提示/标题/分隔行。
- 活动行的 `buildFieldLine` 用 `ansiStyled("  ", "", surface0, false)` 构造
  两个背景空格段再 `sp+label+sp+value` 三次拼接，随后 `settingsRowLine` 又
  扫描宽度并重建一次。
- `keyColW` 等常量行每帧做多次 `lipgloss.ColorProfile().Name()`（经互斥锁）。

`BenchmarkRenderSettingsOverlay` 每帧 42 allocs / ~16.8KB，其中大部分是这些
逐段字符串拼接与重复扫描。可以直接在一个 pre-sized builder 里按 profile
写出每行（TrueColor/Ascii 快路径，量化和多行值保留原回退）。

## What Changes

- 在 `renderSettingsOverlay` 内加一个一次解析的 `profile := lipgloss.ColorProfile().Name()`
  与 `tc := profile == "TrueColor"`、`fast := tc || profile == "Ascii"`。
- 新增本地 helper `writeSettingLine`（或工厂）：
  - 普通字段行：`"  "` + 带标签样式（按 active 选择 lavender/mauve + 可选
    surface0 背景）的标签（含填充到 `labelColW-2`？注意标签宽度按可见列填充，
    保持现有可见对齐逻辑） + `"  "` + 值样式（text，可选 surface0 背景）。
  - 活动行整行：在 TrueColor 下用 `writeStyledOpen("", surface0)` 包住既有
    标签/值内联 SGR（与 `settingsRowLine` 当前字节一致）并在行尾补齐至 lineW。
- 固定提示行（title/topDiv/reloadHint/optsHint/optsEx/sectionLabel）在
  TrueColor/Ascii 下直接写 builder，不再 `ansiStyled`。

## Capabilities

无行为变化；字节级输出保持一致（golden 与 `settings_row_test.go` 等价测试
继续通过）（`skip_specs: true`）。

## Impact

- `internal/tui/render_overlays.go`：`renderSettingsOverlay` 内部重写为
  builder 直写；`settingsLabel/settingsValue/settingsRowLine` 保留供测试与
  回退路径使用。
- `BenchmarkRenderSettingsOverlay` 预期 allocs 与 bytes 明显下降。

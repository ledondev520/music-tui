## Why

封面占位框在 `buildCoverPlaceholderSized` 中硬编码 Nerd Font 私有区字形 `U+F0384`（nf-md-music），绕过了图标集设置。在 Emoji / Plain 图标集（或不支持 Nerd Font 的终端）下，无封面的曲目仍显示 Nerd Font 占位字形，可能渲染为豆腐块。

## What Changes

- 在 `internal/tui/icons.go` 新增 `iconCoverPlaceholder()`，按图标集返回 Nerd Font `\U000f0384` / Emoji `♪`（与 `iconVolumeOn` 单列约定一致）/ Plain `#`（非空 ASCII 兜底）。
- `buildCoverPlaceholderSized` 改用 `iconCoverPlaceholder()`。
- 新增测试：三种图标集下封面占位框包含对应字形；Nerd Font 下保护现有字形。
- 更新 `settings-session` 规格，补充封面占位框随图标集渲染的场景。

## Capabilities

- `settings-session`：切换图标集后，无封面占位框立即按新图标样式渲染。

## Impact

- 文件：`internal/tui/icons.go`、`internal/tui/render.go`、`internal/tui/cover_cache_test.go`（或新测试）。
- 不受影响：有封面曲目的封面渲染、占位框尺寸与缓存逻辑、Nerd Font（默认）显示。

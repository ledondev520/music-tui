## Why

`renderSettingsOverlay` 在设置面板浏览态截断音乐目录值时使用 `val[len(val)-inputW+1:]` 按字节切片：

- 目录名含中文/非 ASCII 时可能从 UTF-8 序列中间切断，产生乱码或非法 UTF-8；
- 当 `inputW` 大于字节长度时还可能越界切片 panic（例如 `len(val)=5, inputW=8 → val[-2:]`，虽然前面有 `strWidth(val) > inputW` 守卫，中文宽度与字节数不一致时仍可能在 `strWidth(val) > inputW` 但 `len(val)-inputW+1` 为负或落在多字节边界上）。

## What Changes

- 设置面板目录值截断改为显示宽度感知、UTF-8/grapheme 安全的前缀省略逻辑（保留末尾 `inputW-1` 列并加 `…` 前缀），不产生非法 UTF-8、不 panic。
- 补充单测覆盖纯 ASCII、CJK 目录、短于宽度的值。
- 不改变设置字段行为与持久化。

## Impact

- 能力：`settings-session` 契约不变（仅修复渲染缺陷）；`skip_specs: true`。
- 文件：`internal/tui/render_overlays.go` 与新增测试。

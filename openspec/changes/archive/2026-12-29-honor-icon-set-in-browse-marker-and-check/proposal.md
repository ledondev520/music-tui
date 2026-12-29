## Why

图标集设置（Nerd Font / Emoji / Plain）旨在让不支持 Nerd Font 的终端也能正常显示图标。但有两处渲染仍硬编码 Nerd Font / Unicode 符号，绕过了图标集：

- 全屏歌词浏览游标行左侧的 `U+F144`（nf-fa-play）直接写在 `renderBrowseCursorLine` 中；在 Emoji / Plain 图标集下仍输出 Nerd Font 私有区字形，无 Nerd Font 的终端会显示为豆腐块或宽度错位。
- 「添加曲目」面板中表示「已在歌单中」的 `✓` 标记硬编码，Plain 模式（ASCII 兜底）下仍输出 Unicode 勾选符，应随图标集提供 ASCII 兜底。

## What Changes

- 在 `internal/tui/icons.go` 新增 `iconBrowseCursor()`，按图标集返回 Nerd Font `U+F144` / Emoji `▶` / Plain `>`；`renderBrowseCursorLine` 使用它并动态计算左侧装饰宽度（`lyricBrowseDecW` 由固定常量改为按图标宽度计算），保证行宽始终等于面板宽度。
- 在 `internal/tui/icons.go` 新增 `iconCheck()`，按图标集返回 Nerd Font `✓` / Emoji `✓` / Plain `+`；「添加曲目」面板中已加入标记改用该函数。
- 新增测试：三种图标集下浏览游标行与添加面板标记均使用对应字形，且浏览游标行可见宽度不因图标集变化而溢出。
- 更新 `settings-session` 规格，补充图标集覆盖歌词浏览游标与歌单标记的场景。

## Capabilities

- `settings-session`：切换图标集后，歌词浏览游标与歌单已加入标记立即按新图标样式渲染。

## Impact

- 文件：`internal/tui/icons.go`、`internal/tui/render_lyrics.go`、`internal/tui/render_tab_playlist.go`、测试文件。
- 不受影响：Nerd Font（默认）下的现有字形与布局；`✓` 在 Nerd Font / Emoji 下保持不变。

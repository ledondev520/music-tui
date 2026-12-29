## Context

`library.Track` 的 `DisplayTitle`、`DisplayArtist`、`DisplayAlbumArtist` 直接返回原始标签；`tui` 中的 `rowMidText`、`displayArtist`、`setTrackMarqueeTexts`、信息浮层 `row()` 等直接拼接这些字符串。lipgloss 的 `Width(n)` 对含 `\n` 的内容按多行排版，边框按最高行拉伸，导致行数增加与宽度错位。

## Decisions

- 在 `internal/library/track.go` 增加导出函数 `SanitizeDisplayText(s string) string`：把任意控制字符（`unicode.IsControl`，含 `\n` `\r` `\t`）替换为一个空格，连续空白折叠为单个空格，首尾 trim。
- 在 `DisplayTitle`、`DisplayArtist`、`DisplayAlbumArtist` 返回值上应用该函数；在 `tui` 的 `rowMidText`、`displayArtist`、分组标题读取（`groupTitle`/`groupSubtitle`）与信息浮层取值处应用同一函数，覆盖直接使用原始字段 `t.Album`/`t.Artist`/`t.AlbumArtist` 的路径。
- 不改动扫描器存储的字段；排序键与去重键仍使用原始字段以保持 SQL 对齐。

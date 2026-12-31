# Design: 补齐零覆盖率导出辅助函数的测试并锁定 README 命令行清单

## 关键决策

- README 旗标对比按小节范围提取（在 `## 命令行 / Command Line` 与下一个 `## ` 之间），避免命中快捷键表或正文中提到的 `--version` 等；提取正则 ``--[a-z0-9-]+`` 并对集合做双向比较。
- `RenderCentered` 测试用 `strWidth`（同包）断言宽度而非字节长度，覆盖 CJK 字符宽度。
- `GetPlaylistByName` 测试复用现有 `openTestStore` 与 `CreatePlaylist` 辅助。

## 备选方案

- 用 `go generate` 生成 README CLI 表：改动大且本轮只求漂移检测，放弃。

# Design: 分组帮助

## 决策

- 分组标题用 `  General:` 等纯文本行，组间一个空行；保持 `Usage: music-tui [music-dir]` 首行与 `Options:` 行不变，避免破坏现有测试及习惯。
- 每个选项行仍为 `  --flag <arg>   description`，只重新归组与统一缩进（flag 列宽固定 34），不删除或改写任何旗标名。
- 现有测试通过 `strings.Contains(help, "--flag")` 检查，只针对 `--export-out` 描述做 `Contains` 检查（描述文本保留原文），因此不会破坏现有断言。

## 备选

- 用 flag 的 `Usage` 自动生成（`fs.PrintDefaults()`）：无法分组且输出顺序按字母序，用户不易查找，弃用。

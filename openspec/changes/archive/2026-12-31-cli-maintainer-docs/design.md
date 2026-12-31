# Design: 更新命令行实现与文档维护约定

## 关键决策

- **约定写入 `ARCHITECTURE.md` 的扩展清单而非新建文档**：仓库已明确文档单一来源（行为契约在 `openspec/specs/`、结构边界在 `ARCHITECTURE.md`、门禁在 `CONTRIBUTING.md`、用户文档在 `README.md`），新增 CLI 约定属于结构检查清单。
- **README 命令行表与 `--help` 分组对齐**：六组主题与帮助输出的 General/Library/Playlists/Play queue/History & stats/Settings & data 对应，减少两处漂移；表格只写摘要，详细描述以 `--help` 为准。
- **README 功能行保留最常用示例**：`--export-playlist`、`--import-playlist`、`--list-playlists`、`--search`、`--stats` 等高频选项仍在功能行出现，完整清单链接到命令行小节，避免用户失去发现入口。
- **不新增自动生成**：README 命令行表手工维护，测试 `TestHelpIsGroupedAndComplete` 继续保证 `--help` 完整；README 与 `--help` 的同步靠检查清单提醒，不引入生成器以免过度工程。

## 备选方案

- 用注释标记块从 `flag.Usage` 源生成 README 表格：改动大且现有 README 生成块仅用于键位表，放弃。
- 把命令行旗标拆到独立的 `docs/CLI.md`：用户文档已集中在 README，且链接锚点在 README 内更易发现，放弃。

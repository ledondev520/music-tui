# 设计

## 决策

- **分组导出命名**：专辑视图用 `<艺术家> - <专辑>`（副标题 + 标题）避免不同艺术家的同名专辑冲突，艺术家视图用艺术家名；通过 `groupTitle` / `groupSubtitle` 取得本地化未知名称后交给 `library.SanitizeFilename`。单组导出复用 `cmdExportTracks` / `playlistExportedMsg`；批量导出新增 `groupBatchExportedMsg` 并使用现有 `uniqueExportPath` 避免覆盖已有文件，与歌单单选导出路径一致。
- **搜索历史存储**：设置键 `search_history` 存 JSON 字符串数组（最新在前）；编解码与去重/上限规则放在 `store` 包（`SearchHistoryLimit = 50`、`DecodeSearchHistory`、`EncodeSearchHistory`），TUI 与 CLI 共用同一解析规则，避免两处逻辑漂移。TUI 在 `recordSearchQuery` 中持久化，`restorePreferences` 批量读取并恢复；非法 JSON 或非字符串元素回退为空列表，超长截断为前 50 条。未提交的草稿不持久化。
- **CLI 清理**：`--clear-search-history` 与其他清理模式一致：只读打开数据库，`--dry-run` 打印 `Would clear N search history entries`，实际删除设置键并打印 `Cleared N search history entries`（N 为可解析条目数）；不触碰其他设置。

## 备选方案

- 把搜索历史存入独立表：需要迁移且收益与 JSON 设置无差别，放弃。
- 分组批量导出覆盖同名文件：与 `--export-all-playlists` 不覆盖已有文件的约定不一致，放弃。

## 文档职责

- 行为契约：`openspec/specs/keybinding-system/spec.md`、`openspec/specs/library-browsing/spec.md`、`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md`（功能特性、生成键位表、命令行旗标表）。
- 变更记录：`CHANGELOG.md`。

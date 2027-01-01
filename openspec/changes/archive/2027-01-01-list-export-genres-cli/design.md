# 设计

## 决策

- **聚合键与标签**：键为 `strings.ToLower(SanitizeDisplayText(Genre))`，跳过空值；显示名取库顺序中首次出现的原始清理标签（保留大小写）。艺术家数按该曲目艺术家（回退专辑艺术家，大小写不敏感）去重计数；最佳格式按 `library.QualityOf` 选最高成员格式。
- **默认顺序与排序**：默认按曲风名大小写不敏感升序（与曲库 `SortGenre` 规则一致，空名已被排除）；`--sort-by name` 同默认，`artists`、`tracks`、`duration` 为降序，稳定排序保持原相对顺序。
- **导出命名**：复用 `writeGroupExportDir` / `exportGroupsDir`，以清理后的曲风名经 `library.SanitizeFilename` 生成文件名，`--csv` 用 `.csv`。查询过滤作用于曲风名与成员艺术家集合（去重），复用 `library.MatchSubstringTerms`。
- **JSON**：`genre`、`artists`、`tracks`、`duration_ms`、`best_format`。

## 备选方案

- 复用 `--list-albums` 的字段：曲风不属专辑层级，字段语义不同，放弃。
- 把空曲风归为 `Unknown Genre`：与收听统计曲风排行排除空曲风的约定不一致，放弃。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行旗标表。
- 变更记录：`CHANGELOG.md`。

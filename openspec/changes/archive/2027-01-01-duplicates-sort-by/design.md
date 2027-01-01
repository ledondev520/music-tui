# 设计

## 决策

- TUI 新增 `duplicatesSortOrder`（identity/count/quality）存于 `DuplicatesState`；`o` 循环并在 `renderDuplicatesOverlay` 标题旁渲染 `renderSortChip`（复用现有排序标签渲染函数或新增 i18n 键）；排序通过在 `applyDuplicatesFilter` 之后生成 `dupOrder` 显示索引实现：`duplicatesIndexOf`/`duplicatesViewLen` 按 `dupOrder`+过滤索引，底层 `dupGroups` 保持身份序。关闭浮层时 `closeOverlay` 重置为 identity 并清空 `dupOrder`/`dupFiltered`。
- CLI 新增 `validDuplicateSortBy(field)`（`identity`、`count`、`quality`），`cliArgs.duplicateSortBy` 由 `--sort-by` 在重复报告模式下取值；`sortDuplicateGroups(groups, field)` 在 `filterDuplicateGroups` 之后、`applyLimitGroups` 之前稳定排序（`count` 比较 `len(Tracks)` 降序；`quality` 比较 `library.QualityOf(g.BestFormat)` 升序；ties 保留输入身份序）。
- `--sort-by count` 等只对重复报告模式有效，其他模式仍走原校验；`completionValueFlags` 为重复报告相关选项提供 `identity count quality`？为保持补全简单，`--sort-by` 候选集合追加 `count`/`quality` 会污染列表类候选，因此仅更新帮助文本与 README 说明，不改补全候选（现有补全测试覆盖 `--sort-by` 精确候选串，改动会牵动多个断言；本轮保持 `--sort-by` 全局候选不变，用独立校验接受重复报告三值）。

## 备选方案

- 在浮层用 `S` 切换：与其它浮层 `o` 不一致，放弃。

## 文档职责

- 行为契约：`openspec/specs/playback-history/spec.md`、`keybinding-system`、`cli-launcher`。
- 用户文档：`README.md` 重复曲目行、键表、命令行表。
- 变更记录：`CHANGELOG.md`。

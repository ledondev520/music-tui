# 设计

## 决策

- `runListSearchHistory(st, query, sortBy, limit, stdout, stderr)` 读取 `st.GetSetting(store.KeySearchHistory)` 后用 `store.DecodeSearchHistory` 解码，复用 `library.MatchSubstringTerms` 对单字段 `[]string{q}` 过滤；排序：默认原序，`text` 用 `sort.SliceStable` 比较 `strings.ToLower`，`length` 比较 `len([]rune(q))`；`limit` 截断；文本输出每条一行后打印 `%d search history entries`（单数 `1 search history entry` 与其它列表风格一致？采用与 `--list-tracks` 风格一致的 `%d search history entries`），JSON 用 `json.MarshalIndent` 输出数组（`[]` 非 null）。
- 参数：`listSearchHistory`/`listSearchHistoryJSON` 布尔旗标；`--sort-by` 校验新增 `validSearchHistorySortBy`（`text`、`length`、空）当且仅当列表模式时生效；`--query`/`--limit` 允许列表加上这两个旗标；modeCount 计入两个旗标；
- `main.go` 在 `clearSearchHistory` 附近分派。

## 备选方案

- 让 `--get-setting search_history` 带排序：违背原始设置语义，放弃。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行表。
- 变更记录：`CHANGELOG.md`。

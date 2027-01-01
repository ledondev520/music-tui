# 设计

## CLI

- `cli_args.go`：`searchHistoryRemove []string`（`stringListFlag`，旗标 `--remove-search-history`，可重复），空值校验与其他 `--remove-*` 旗标一致；放入 `modeCount` 与冲突 switch（`--remove-search-history cannot be combined with other modes`），帮助行放在 `--clear-search-history` 附近。
- `cli_lyrics.go`：`runRemoveSearchHistory(st, queries, dryRun, stdout, stderr)` 读取 `store.KeySearchHistory` 并用 `store.DecodeSearchHistory` 解码（非法值视为空），对每条待删查询做 `strings.TrimSpace` 精确匹配（区分大小写，保持其余条目原顺序），`--dry-run` 打印 `Would remove %d search history entries`，否则用 `store.EncodeSearchHistory` 写回（全删时编码为空串等同清除）并打印 `Removed N search history entries`。
- `main.go` 在 `clearSearchHistory` 分派附近分派。

## TUI

- `keymap.go`：`actionSearchHistDelete ActionID = "library.search_history_delete"`，绑定 `ctrl+x`（`ctrl+x` 未出现在 forbiddenKeys；`Ctrl+X` 在输入框内不与文本编辑冲突，bubbles textinput 只在有绑定动作时被拦截），作用域仅 `scopeInputSearch`，`groupNav`，优先级 70。
- `keys_search.go`：`handleSearchAction` 增加 `case actionSearchHistDelete`：无历史或 `searchHistIdx < 0` 时 no-op；否则删除 `a.searchHistory[searchHistIdx]`，若剩余条目中有更旧的（原索引未越界）则保持 `searchHistIdx` 指向下一条更旧记录，否则回到草稿态（`resetSearchHistoryCursor` 并把输入恢复为 `searchHistDraft`）；重新 `applySearchInputValue()`，`saveSetting(store.KeySearchHistory, store.EncodeSearchHistory(a.searchHistory))`，设置 `statusMsg = fmt.Sprintf(T("search_history_removed"), removed)` 与 `statusMsgExpiry = now.Add(statusMsgDuration)`。
- `i18n.go`：新增 `action_search_history_delete`（EN `Delete selected search history entry` / ZH `删除选中的搜索历史`）和 `search_history_removed`（EN `Search history: removed %s` / ZH `搜索历史：已删除 %s`）。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`、`openspec/specs/library-browsing/spec.md`、`openspec/specs/keybinding-system/spec.md`。
- 用户文档：`README.md` 命令行表与快捷键说明。
- 变更记录：`CHANGELOG.md`。

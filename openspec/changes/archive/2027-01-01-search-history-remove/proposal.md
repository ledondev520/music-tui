# search-history-remove

## 为什么

搜索历史已经可在 TUI 搜索框用 `Ctrl+P`/`Ctrl+N` 回填，也可用 CLI 列出和清空，但无法删除单条误提交的查询；CLI 也没有按查询移除的入口，只能整份清空。

## 改什么

- CLI 新增可重复旗标 `--remove-search-history <query>`：从持久化的 `search_history` 删除精确匹配（去除首尾空白后比较）的查询，打印 `Removed N search history entries`（`--dry-run` 为 `Would remove N search history entries`），其余条目顺序不变，未命中为 0 且成功退出。
- TUI 搜索输入作用域新增 `library.search_history_delete` 绑定到 `Ctrl+X`：删除当前选中（最近一次 `Ctrl+P`/`Ctrl+N` 回填）的那条历史并前移游标到下一个更旧条目（无更旧条目时恢复草稿），持久化新的历史并显示 `Search history: removed <query>` 状态提示；未在回填态或历史为空时按键不改变任何状态。帮助浮层与 README 键位表列出该绑定。

## 不做

- 不改变历史排序、去重与 50 条上限规则。

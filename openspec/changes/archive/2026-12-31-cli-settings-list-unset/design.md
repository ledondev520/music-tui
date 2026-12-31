# Design: 设置项列表与删除命令行

## 决策

- `Store.AllSettings()` 执行 `SELECT key, value FROM settings ORDER BY key` 并返回 map；文本输出在 CLI 层按键排序（`sort.Strings`）以避免依赖 map 迭代顺序；JSON 对象由 `json.MarshalIndent` 按键排序输出（Go 标准库对 map 键排序）。
- `Store.DeleteSettings(keys ...string)` 单事务 `DELETE FROM settings WHERE key = ?`，忽略空白键并返回 `RowsAffected` 累计；重复键只计一次。
- `--unset-setting` 使用现有 `stringListFlag` 收集可重复值；校验与 `--set-setting` 相同（空白/无值退出 2）；模式计数与冲突分支显式报错。
- 输出 `Removed N settings` 与 `Set N settings` 对称。

## 备选

- 用 `--unset-setting=<键>` 单值：可重复更符合批量脚本，弃用单值限制。

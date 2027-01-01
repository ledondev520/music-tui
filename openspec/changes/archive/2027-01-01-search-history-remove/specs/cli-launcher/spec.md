## ADDED Requirements

### Requirement: 按查询删除搜索历史

命令行 SHALL 支持可重复的一次性模式 `--remove-search-history <查询>`：读取设置键 `search_history` 并按 `store.DecodeSearchHistory` 规则解码（非法值视为空），删除去除首尾空白后与任一参数精确相等的查询，其余条目保持原有顺序，写回编码后的历史（全部删除时等同于清除设置）；打印 `Removed <N> search history entries`，`--dry-run` 只打印 `Would remove <N> search history entries` 且不写库；未命中或空历史打印 0 并成功退出 0。空参数退出 2，与其他一次性模式互斥（退出 2），并出现在帮助输出中。

#### Scenario: 删除指定查询

- **WHEN** 设置 `search_history` 为 `["s:miles","a:kind","t:blue"]`，用户运行 `--remove-search-history " a:kind "`
- **THEN** 输出 `Removed 1 search history entries` 且设置写回为 `["s:miles","t:blue"]`

#### Scenario: 预览与未命中

- **WHEN** 用户运行 `--remove-search-history missing --dry-run`
- **THEN** 输出 `Would remove 0 search history entries` 且设置保持不变
- **WHEN** 用户运行 `--remove-search-history ""` 或与 `--stats` 组合
- **THEN** 退出 2 并在标准错误输出提示

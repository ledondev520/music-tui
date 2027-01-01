## ADDED Requirements

### Requirement: 搜索历史列表

命令行 SHALL 提供只读模式 `--list-search-history` 与 `--list-search-history-json`：按 `store.DecodeSearchHistory` 规则解码 `search_history` 设置（去空白、去重、上限 50，非法值视为空），文本模式每条查询一行后打印 `<N> search history entries`，JSON 模式输出字符串数组（空时为 `[]`）；两者 SHALL 支持 `--query`（共享子串匹配）、`--limit` 与 `--sort-by text|length`（默认保持最新在前，未知字段退出 2）。这两个模式 SHALL 与其他一次性模式互斥（退出 2）、不修改数据库，并出现在帮助输出中。

#### Scenario: 列出搜索历史

- **WHEN** 设置 `search_history` 为 `["s:miles","a:kind"]`，用户运行 `--list-search-history`
- **THEN** 输出两行 `s:miles`、`a:kind` 与 `2 search history entries`

#### Scenario: 过滤排序与 JSON

- **WHEN** 用户运行 `--list-search-history-json --query kind`
- **THEN** 输出只含 `a:kind` 的 JSON 数组

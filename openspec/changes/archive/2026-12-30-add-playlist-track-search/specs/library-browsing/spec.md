## MODIFIED Requirements

### Requirement: 搜索语义统一

搜索 SHALL 大小写不敏感，默认匹配标题、艺术家、专辑；SHALL 支持 `s:`、`a:`、`t:`、`f:` 前缀限定字段；本地库、“添加到歌单”面板与歌单曲目层级 SHALL 使用相同语义。

#### Scenario: 默认搜索

- **WHEN** 用户输入 `blue`
- **THEN** 标题、艺术家或专辑包含 `blue` 的曲目都会出现

#### Scenario: 前缀搜索

- **WHEN** 用户输入 `a:kind`
- **THEN** 仅专辑名包含 `kind` 的曲目出现

#### Scenario: 添加面板同语义

- **WHEN** 用户在添加曲目面板输入相同查询
- **THEN** 结果集合与本地库搜索一致

#### Scenario: 歌单曲目层级同语义

- **WHEN** 用户在歌单曲目层级输入与本地库相同的查询
- **THEN** 结果集合与本地库搜索按相同规则匹配当前歌单内的曲目

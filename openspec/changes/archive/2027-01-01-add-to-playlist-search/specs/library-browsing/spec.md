## ADDED Requirements

### Requirement: 添加到歌单浮层走统一搜索语义

「添加到歌单」浮层搜索 SHALL 使用与歌单列表名称过滤相同的统一搜索语义：大小写不敏感子串、空白分隔多词 AND、双引号短语、已知字段前缀（如 `s:` `t:`）按名称剩余部分匹配、前缀 `-` 排除词项；单独的 `-` 与引号内的 `-` 按字面处理。

#### Scenario: 浮层搜索与歌单列表过滤一致

- **WHEN** 两个歌单分别为 Night Drive 与 Night Owl，用户在「添加到歌单」浮层搜索 `night -owl`
- **THEN** 浮层只显示 Night Drive

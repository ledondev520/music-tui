## MODIFIED Requirements

### Requirement: 搜索查询历史

应用 SHALL 在会话内记录已提交的搜索查询：每次通过搜索输入按 `Enter` 提交（播放选中项）时把当前输入文本去除首尾空白后记入历史（空串忽略；重复查询移到最前；最多保留最近 50 条）。历史 SHALL 持久化到设置键 `search_history`（JSON 字符串数组，最新在前），应用重启后恢复并沿用同样的去重与上限规则；设置值缺失、JSON 非法或含非字符串元素时 SHALL 回退为空历史。搜索输入打开时按 `Ctrl+P` SHALL 依次回填更早的历史查询并同步重算当前作用域的过滤结果，按 `Ctrl+N` SHALL 前进并在越过最新一条后恢复打开时正在输入的草稿文本；历史为空时按键不改变输入。搜索输入打开且已回填某条历史时按 `Ctrl+X` SHALL 从历史中删除该条并持久化，游标前移到下一条更旧查询；若被删条目已是最旧一条则回到草稿态并恢复草稿文本；未处于回填态或历史为空时按键不改变任何状态；删除后显示包含被删查询的状态提示。关闭搜索后草稿不保留。

#### Scenario: 回填历史查询

- **WHEN** 用户在本地曲库依次搜索 `s:miles` 并按 `Enter`、搜索 `a:kind` 并按 `Enter`，再次按 `/` 打开搜索后按 `Ctrl+P`
- **THEN** 输入框填充 `a:kind` 且曲库列表按该查询过滤
- **WHEN** 再按一次 `Ctrl+P`
- **THEN** 输入框填充 `s:miles` 且过滤结果更新
- **WHEN** 按 `Ctrl+N` 两次
- **THEN** 输入框恢复为打开搜索时的草稿文本

#### Scenario: 去重与上限

- **WHEN** 用户依次提交 `x`、`y`、`x` 三个查询后按 `Ctrl+P`
- **THEN** 第一次回填为 `x`，再按一次为 `y`
- **WHEN** 会话内提交超过 50 条不同查询
- **THEN** 历史只保留最近 50 条

#### Scenario: 跨会话恢复与非法值回退

- **WHEN** 用户提交查询 `s:miles` 后退出并重新启动应用，再次按 `/` 后按 `Ctrl+P`
- **THEN** 输入框回填 `s:miles`
- **WHEN** 设置键 `search_history` 的值为非法 JSON
- **THEN** 启动后历史为空且按 `Ctrl+P` 不改变输入

#### Scenario: 删除选中历史条目

- **WHEN** 历史为 `["a:portrait","s:miles"]`，用户打开搜索框按 `Ctrl+P` 回填 `a:portrait` 后按 `Ctrl+X`
- **THEN** 历史变为 `["s:miles"]` 并持久化，输入框回填 `s:miles`，状态提示包含 `a:portrait`
- **WHEN** 再按 `Ctrl+X` 删除最后一条
- **THEN** 历史为空、输入框恢复打开时的草稿文本

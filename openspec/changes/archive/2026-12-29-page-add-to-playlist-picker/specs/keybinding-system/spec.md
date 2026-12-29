## MODIFIED Requirements

### Requirement: 固定分组顺序

所有键位提示 SHALL 按「退出/取消 → 主操作 → 导航 → 播放 → 当前对象 → 视图/面板 → 系统」分组排列；组内按 `ShortRank` 降序、ActionID 升序排列。同一 scope 的两次渲染 SHALL 产生相同顺序。

#### Scenario: 顺序稳定

- **WHEN** 同一 scope 连续渲染两次键位提示
- **THEN** 两次 chip 顺序完全一致

#### Scenario: 共享键位置一致

- **WHEN** 用户在曲库与歌单曲目层之间切换
- **THEN** `?`、主操作与退出 chip 保持在相同槽位
- **AND** 只有上下文动作槽随 scope 变化

#### Scenario: 队列浮层翻页绑定

- **WHEN** 队列浮层 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`

#### Scenario: 分组视图翻页绑定

- **WHEN** 分组视图 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`

#### Scenario: 歌单列表翻页绑定

- **WHEN** 歌单列表 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`

#### Scenario: 添加到歌单浮层导航绑定

- **WHEN** 「添加到歌单」浮层 scope 解析 `nav.page_down` / `nav.page_up` 或 `nav.top` / `nav.bottom`
- **THEN** 翻页键分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`
- **AND** 首尾键匹配 `g` 与 `G`

#### Scenario: 帮助与信息浮层翻页绑定

- **WHEN** 帮助浮层或信息浮层 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`
- **AND** 触发后浮层正文向下或向上滚动一个实际可见正文高度（按该浮层实际 hint 行数计算，不跳行）

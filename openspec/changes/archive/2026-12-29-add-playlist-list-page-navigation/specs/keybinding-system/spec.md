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

### Requirement: 分组视图不继承曲目层动作

Albums / Artists 分组视图 SHALL NOT 把仅属于曲目列表的 ActionID 加入自己的 scope 栈；`a`、`i`、`e`、`E` SHALL NOT 在该视图解析到动作，避免作用于隐藏的平铺光标。

#### Scenario: 分组视图按键无副作用

- **WHEN** 用户在专辑视图按 `e`
- **THEN** 队列内容不变
- **AND** 该键不出现在当前上下文的键位提示中

#### Scenario: 收藏仍作用于选中分组

- **WHEN** 用户在专辑视图选中第二个专辑并触发 `library.like`
- **THEN** 收藏状态作用于该专辑的曲目
- **AND** 不作用于平铺列表中隐藏光标的曲目

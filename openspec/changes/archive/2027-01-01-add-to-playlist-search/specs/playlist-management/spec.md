## ADDED Requirements

### Requirement: 添加到歌单浮层搜索

「添加到歌单」浮层 SHALL 支持 `/`（`library.search`）打开浮层内搜索输入，按统一搜索语义（大小写不敏感、空白分隔 AND、引号短语、已知字段前缀按名称子串匹配、`-` 排除）实时过滤浮层内歌单行；过滤 SHALL 只隐藏不匹配的歌单，SHALL NOT 修改歌单数据或选中目标。过滤态下导航动作 SHALL 移动显示行光标，确认动作 SHALL 作用于显示光标对应的真实歌单并与新建流程互不干扰。输入态 `Enter` SHALL 确认当前显示歌单并关闭浮层，`Esc` SHALL 取消输入并清除浮层查询；输入关闭且过滤生效时 `Esc` SHALL 先清除过滤，再次按 `Esc` 关闭浮层。过滤生效且输入关闭时浮层标题 SHALL 显示查询词与 `library.clear_filter` 键位提示；无匹配时 SHALL 显示包含查询词的本地化空态与清除提示。歌单列表刷新后过滤结果 SHALL 按最新列表重算并夹紧光标；关闭浮层 SHALL 清除过滤状态。

#### Scenario: 过滤并选择歌单

- **WHEN** 「添加到歌单」浮层包含 Night Drive 与 Morning Mix 且用户按 `/` 输入 `night` 后按 `Enter`
- **THEN** 浮层只显示 Night Drive，且当前曲目被加入 Night Drive

#### Scenario: 清除过滤与关闭

- **WHEN** 浮层过滤生效且输入关闭时用户按 `Esc`，随后再次按 `Esc`
- **THEN** 第一次清除过滤并恢复全部歌单，第二次关闭浮层且不修改歌单

#### Scenario: 无匹配歌单

- **WHEN** 用户在浮层搜索一个不匹配任何歌单的名称
- **THEN** 浮层显示包含查询词的空态与清除提示

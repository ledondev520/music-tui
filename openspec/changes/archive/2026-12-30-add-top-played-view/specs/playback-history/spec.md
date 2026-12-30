## ADDED Requirements

### Requirement: 最常播放浮层

应用 SHALL 提供最常播放浮层：触发 `library.top_played` SHALL 打开浮层并异步加载累计播放统计，按累计播放次数降序（次数相同按最近播放时间降序）显示仍存在于曲库中的曲目及其播放次数；无记录时显示本地化空态。浮层 SHALL 支持导航、`Enter`（`top_played.play_selected`）播放选中曲目并关闭、`queue.append` / `queue.insert_next` 入队、`library.like` 收藏、`top_played.clear` 清空播放统计（浮层保持打开，不影响当前播放、队列与歌单）与 `top_played.close` 关闭；统计为空时 footer 只保留关闭提示。

#### Scenario: 打开最常播放浮层

- **WHEN** 已有播放统计时用户触发 `library.top_played`
- **THEN** 浮层按播放次数降序显示曲目与次数
- **AND** 光标位于首行

#### Scenario: 播放选中曲目

- **WHEN** 最常播放浮层打开且用户按 `Enter`
- **THEN** 播放光标选中的曲目
- **AND** 浮层关闭

#### Scenario: 清空统计

- **WHEN** 浮层非空且用户触发 `top_played.clear`
- **THEN** 全部播放统计被清除且浮层显示空态
- **AND** 状态栏显示清空提示

#### Scenario: 入队与收藏

- **WHEN** 用户在浮层对光标曲目触发 `queue.append`、`queue.insert_next` 或 `library.like`
- **THEN** 曲目被加入队列或切换收藏状态
- **AND** 浮层保持打开且光标不变

#### Scenario: 空态与无色终端

- **WHEN** 没有任何播放统计，或以 Ascii profile 渲染
- **THEN** 浮层显示本地化空态文案
- **AND** 输出不包含 SGR 转义序列

### Requirement: 最常播放浮层搜索

最常播放浮层 SHALL 支持 `/`（`library.search`）打开搜索输入框，使用与本地曲库一致的统一搜索语义（含 `s:`/`a:`/`t:`/`f:`/`g:`/`y:` 前缀）实时过滤显示行；过滤只隐藏不匹配行，不修改播放统计。过滤态下导航与操作 SHALL 作用于显示行对应的真实条目；`Esc` 在输入态取消并清除过滤，输入关闭且过滤生效时先清除过滤再关闭浮层。过滤生效且输入关闭时头部 SHALL 显示查询词与 `library.clear_filter` 提示；无匹配时显示包含查询词的空态与清除提示；统计刷新后过滤结果 SHALL 重算并夹紧光标；清空统计 SHALL 同时清除过滤。

#### Scenario: 搜索过滤

- **WHEN** 用户在浮层按 `/` 并输入带前缀的查询（如 `a:`）
- **THEN** 浮层按统一搜索语义只显示匹配的统计行
- **AND** 光标与操作作用于显示行对应的真实条目

#### Scenario: 过滤 chip 与清除

- **WHEN** 用户关闭搜索输入但过滤仍生效，按 `Esc`
- **THEN** 头部显示查询词与清除提示
- **AND** 按 `Esc` 先清除过滤，再次按 `Esc` 关闭浮层

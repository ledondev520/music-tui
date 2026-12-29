## MODIFIED Requirements

### Requirement: 分组视图不继承曲目层动作

Albums / Artists 分组视图 SHALL NOT 把仅属于曲目列表的 ActionID 加入自己的 scope 栈；`a`、`e`、`E` SHALL NOT 在该视图解析到动作，避免作用于隐藏的平铺光标；只读的 `library.track_info`（`i`）SHALL 可在分组视图解析并作用于当前选中的分组；`library.search`（`/`）SHALL 可在分组视图解析并发起曲库搜索。

#### Scenario: 分组视图按键无副作用

- **WHEN** 用户在专辑视图按 `e`
- **THEN** 队列内容不变
- **AND** 该键不出现在当前上下文的键位提示中

#### Scenario: 收藏仍作用于选中分组

- **WHEN** 用户在专辑视图选中第二个专辑并触发 `library.like`
- **THEN** 收藏状态作用于该专辑的曲目
- **AND** 不作用于平铺列表中隐藏光标的曲目

#### Scenario: 分组视图查看分组曲目信息

- **WHEN** 用户在 Albums 或 Artists 分组视图选中一个分组并触发 `library.track_info`
- **THEN** 曲目信息浮层展示该分组第一首曲目的元数据
- **AND** 该键出现在分组视图的帮助浮层与 README 分组表中

#### Scenario: 分组视图发起搜索

- **WHEN** 用户在 Albums 或 Artists 分组视图按 `/`
- **THEN** 该键解析为 `library.search` 并打开搜索输入框
- **AND** 该键出现在分组视图的帮助浮层与 README 分组表中

## MODIFIED Requirements

### Requirement: 分组视图发起搜索并恢复视图

在 Albums / Artists 分组视图触发 `library.search` 并输入查询时，程序 SHALL 记住当前分组视图并切换到平铺曲目结果视图展示搜索过滤；搜索取消（`library.search_cancel`）或过滤清除后，SHALL 恢复搜索前的分组视图并保留搜索前的分组光标位置，SHALL NOT 重置为首项。

#### Scenario: 分组视图搜索后取消

- **WHEN** 用户在 Albums 视图按 `/` 输入查询后按 `Esc` 取消搜索
- **THEN** 搜索期间列表以平铺曲目视图显示过滤结果
- **AND** 取消搜索后恢复 Albums 视图与完整曲目列表

#### Scenario: 取消搜索保留分组光标

- **WHEN** 用户在 Albums 或 Artists 视图选中第 2 个分组后按 `/` 搜索，随后按 `Esc` 取消搜索
- **THEN** 恢复分组视图
- **AND** 分组光标仍位于第 2 个分组

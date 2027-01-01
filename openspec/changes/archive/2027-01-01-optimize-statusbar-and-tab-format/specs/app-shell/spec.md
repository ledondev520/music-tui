## ADDED Requirements

### Requirement: 状态栏与分组计数文案逐字节等价

量化色彩 profile 下的状态栏队列计数 chip 与分组列表头部（及右侧计数列宽度测量）SHALL 与 `fmt.Sprintf(<模板>, <数量>)` 逐字节一致：单一 `%d` 模板不经过 fmt 直接写入数字，其余模板 SHALL 回退到 `fmt.Sprintf`；中英文模板对 0 到多位数量的输出与显示宽度相同。

#### Scenario: 计数文案与宽度一致

- **WHEN** 对 0、1、9、10、99、100、12345 等数量分别使用直接写入路径与 `fmt.Sprintf` 路径渲染 `queue_count` 与 `library_count` 模板
- **THEN** 两者输出字符串与显示宽度完全相同
- **AND** 含两个占位符或非 `%d` 占位符的模板仍得到与 `fmt.Sprintf` 相同的结果

## MODIFIED Requirements

### Requirement: 设置面板键盘行为

设置面板 SHALL 为模态：浏览态下方向动作滚动字段，确认动作进入编辑或切换取值，编辑态确认动作保存、取消动作取消，关闭动作关闭面板；全局重新扫描在设置编辑态 SHALL 先保存当前字段（音乐目录或 p2chip 选项）再触发同步。

#### Scenario: 取消编辑

- **WHEN** 用户在文本字段编辑态触发取消动作
- **THEN** 放弃本次输入并返回浏览态

#### Scenario: 编辑态重扫

- **WHEN** 用户在目录编辑态触发 `global.reload`
- **THEN** 当前输入先保存并开始同步
- **AND** 面板保持打开

#### Scenario: 选项编辑态重扫

- **WHEN** 用户在 p2chip 选项编辑态修改输入后触发 `global.reload`
- **THEN** 新选项被保存并持久化
- **AND** 值变化时清除旧的 8-bit 转换缓存
- **AND** 开始同步且面板保持打开

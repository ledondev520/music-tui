## MODIFIED Requirements

### Requirement: 状态栏不超出终端宽度

状态栏 SHALL 按当前 pinned chip 的实际宽度预留状态消息空间；超宽状态消息 SHALL 截断并以单个省略号结尾；任何终端宽度下渲染结果 SHALL NOT 超过终端宽度。

#### Scenario: 长状态消息

- **WHEN** 终端宽度足以保留 pinned chip 但不足以显示完整状态消息（如宽度为 80）
- **THEN** 状态消息被截断并以单个省略号结尾
- **AND** 状态栏可见宽度不超过 40 列

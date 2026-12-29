## ADDED Requirements

### Requirement: 编辑态重扫的目录校验

设置面板编辑态触发 `global.reload` 时，SHALL 仅在目录存在且为目录时保存并切换到新目录；校验失败 SHALL 提示目录不存在并保持原目录不变；输入为空 SHALL 沿用当前音乐目录，而非使用占位符文本。

#### Scenario: 无效路径重扫

- **WHEN** 用户在目录编辑态输入一个不存在的路径并触发 `global.reload`
- **THEN** 状态栏提示目录不存在
- **AND** 当前音乐目录与已持久化目录保持原值
- **AND** 不启动曲库同步

#### Scenario: 空输入重扫

- **WHEN** 用户清空目录输入并触发 `global.reload`
- **THEN** 使用当前音乐目录进行校验与同步
- **AND** 不把占位符文本作为目录路径

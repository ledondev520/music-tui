## ADDED Requirements

### Requirement: 最近播放浮层入队收藏键位

键位注册表 SHALL 在最近播放浮层作用域下解析 `queue.append`、`queue.insert_next` 与 `library.like` 到其既有物理键（`e`、`E`、`L`），并 SHALL NOT 因其他页面遮罩改变这些键在本作用域的解析结果；README 生成表 SHALL 在最近播放分组列出这些键。

#### Scenario: 浮层内按键解析

- **WHEN** 最近播放浮层打开且用户按 `e`、`E` 或 `L`
- **THEN** 分别解析为 `queue.append`、`queue.insert_next` 与 `library.like`
- **AND** 浮层保持打开

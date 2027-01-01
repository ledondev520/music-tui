## ADDED Requirements

### Requirement: 重复曲目报告导出全部成员键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `duplicates.export_all_m3u` 绑定到 `W`；其他作用域 SHALL NOT 把该键解析为这个动作。触发时 SHALL 把当前显示的全部重复组（过滤生效时只含匹配组）的每个成员按显示顺序与组内原有顺序写出到 `<数据目录>/exports/<全部成员导出名称>.m3u`，状态栏显示 `Exported to <路径>`；无重复组时写出仅含 `#EXTM3U` 头的文件。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 导出全部重复成员

- **WHEN** 重复曲目报告浮层显示两个重复组（每组 2 首），用户按 `W`
- **THEN** 写出 `<数据目录>/exports/Duplicates all.m3u`，文件按显示顺序包含全部 4 首曲目且组内保持原有顺序

#### Scenario: 过滤后导出与键位范围

- **WHEN** 浮层过滤查询生效时按 `W`
- **THEN** 导出的文件只包含匹配组的全部成员
- **WHEN** 用户在本地曲目列表按 `W`
- **THEN** 解析结果不是 `duplicates.export_all_m3u`

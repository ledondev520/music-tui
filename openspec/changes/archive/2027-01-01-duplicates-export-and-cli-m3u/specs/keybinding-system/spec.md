## ADDED Requirements

### Requirement: 重复曲目报告导出 M3U 键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `duplicates.export_m3u` 绑定到 `w`；其他作用域 SHALL NOT 把 `w` 解析为该动作。触发时 SHALL 把当前显示的全部重复组（过滤生效时只含匹配组）的最佳格式成员按显示顺序写出到 `<数据目录>/exports/<重复报告标题>.m3u`，状态栏显示 `Exported to <路径>`；无重复组时写出仅含 `#EXTM3U` 头的文件。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 导出显示的最佳成员

- **WHEN** 重复曲目报告浮层显示 2 个重复组，用户按 `w`
- **THEN** 写出 `<数据目录>/exports/Duplicates.m3u`，文件按显示顺序包含两组各自的最佳格式成员，状态栏显示导出路径

#### Scenario: 仅浮层作用域生效

- **WHEN** 用户在普通曲目列表按 `w`
- **THEN** 按键不解析为 `duplicates.export_m3u`

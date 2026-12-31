## ADDED Requirements

### Requirement: 收听统计浮层导出 M3U

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.export_m3u` 绑定到 `w`，其他作用域 SHALL NOT 把该键解析为这个动作。触发时 SHALL 把已加载播放日志中仍有曲库记录的曲目（应用当前过滤查询时只含匹配曲目）按播放次数降序、标题升序、ID 升序写出到 `<数据目录>/exports/<收听统计标题>.m3u`，状态栏显示 `Exported to <路径>`；无播放记录时写出仅含 `#EXTM3U` 头的文件；写入失败显示 `Export failed: <原因>`。

#### Scenario: 导出播放过的曲目

- **WHEN** 收听统计浮层显示 3 首播放过的曲目（播放次数分别为 3、2、1），用户按 `w`
- **THEN** 写出 `<数据目录>/exports/Listening stats.m3u`，文件按播放次数降序含这 3 首曲目，状态栏显示导出路径

#### Scenario: 过滤后导出与空日志

- **WHEN** 收听统计浮层过滤查询生效时按 `w`
- **THEN** 导出的文件只包含过滤后仍有播放记录的曲目
- **WHEN** 播放日志为空时按 `w`
- **THEN** 写出仅含 `#EXTM3U` 头的文件

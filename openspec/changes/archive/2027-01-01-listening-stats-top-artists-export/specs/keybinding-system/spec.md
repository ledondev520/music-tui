## ADDED Requirements

### Requirement: 收听统计艺术家导出键位

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.export_artists_m3u` 绑定到 `W`；触发时 SHALL 把最常播放艺术家排行中各艺术家的已播放曲目按排行榜顺序（同一艺术家内按播放次数降序、标题升序）写出到 `<数据目录>/exports/<艺术家导出名称>.m3u`，状态栏显示 `Exported to <路径>`；无排行时写出仅含 `#EXTM3U` 头的文件。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 导出艺术家排行曲目

- **WHEN** 收听统计浮层显示 Miles（2 次）与 Bill（1 次）的艺术家排行，用户按 `W`
- **THEN** 写出 `<数据目录>/exports/Listening stats artists.m3u`，文件按 Miles 的曲目在前、Bill 的曲目在后

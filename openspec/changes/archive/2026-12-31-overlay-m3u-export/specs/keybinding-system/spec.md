## ADDED Requirements

### Requirement: 浮层曲目 M3U 导出

键位注册表 SHALL 在队列浮层把 `queue.export_m3u` 绑定到 `w`、在最近播放浮层把 `replay.export_m3u` 绑定到 `w`、在最常播放浮层把 `top_played.export_m3u` 绑定到 `w`；其他作用域 SHALL NOT 把这些键解析为对应动作。触发时 SHALL 把当前浮层列表中的曲目按显示顺序写出到 `<数据目录>/exports/<名称>.m3u`（队列跳过已不在曲库的条目，名称为队列默认歌单名 / 最近播放标题 / 最常播放标题），状态栏显示 `Exported to <路径>`；写入失败或无存储时显示 `Export failed: <原因>`。空列表 SHALL 写出仅含 `#EXTM3U` 头的文件。

#### Scenario: 队列导出为 M3U

- **WHEN** 队列含曲库内的 A、B 两首曲目，用户在队列浮层按下 `w`
- **THEN** 写出 `<数据目录>/exports/Queue.m3u`，内容按队列顺序含 A、B，状态栏显示导出路径

#### Scenario: 最近播放与最常播放导出

- **WHEN** 最近播放浮层显示 2 首曲目，用户按下 `w`
- **THEN** 写出 `<数据目录>/exports/Recently Played.m3u` 并包含这两首曲目
- **WHEN** 最常播放浮层显示 2 首曲目，用户按下 `w`
- **THEN** 写出 `<数据目录>/exports/Most played.m3u` 并包含这两首曲目

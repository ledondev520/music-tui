## ADDED Requirements

### Requirement: 歌单曲目列表导出 M3U

歌单曲目列表触发 `library.export_m3u` SHALL 把当前显示的曲目（遵守搜索过滤与显示顺序）写出为扩展 M3U 文件到 `<数据目录>/exports/<歌单名>.m3u`（收藏歌单映射为 `Favorites`，文件名经安全化处理），状态栏显示 `Exported to <路径>`；空列表写出仅含 `#EXTM3U` 头的文件。导出 SHALL NOT 修改歌单或播放队列。

#### Scenario: 导出过滤后的歌单曲目

- **WHEN** 歌单 Road 含三首曲目，用户在其曲目列表搜索过滤出两首后按 `w`
- **THEN** 写出 `<数据目录>/exports/Road.m3u`，按显示顺序只包含这两首曲目，状态栏显示导出路径

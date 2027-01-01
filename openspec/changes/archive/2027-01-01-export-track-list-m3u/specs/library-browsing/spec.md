## ADDED Requirements

### Requirement: 本地曲目列表导出 M3U

本地曲库平铺曲目列表触发 `library.export_m3u` SHALL 把当前显示的曲目（遵守格式偏好与搜索过滤，按当前排序与显示顺序）写出为扩展 M3U 文件到 `<数据目录>/exports/<库标题>.m3u`（库标题为本地化的库名称，经安全化文件名处理），状态栏显示 `Exported to <路径>`；空列表 SHALL 写出仅含 `#EXTM3U` 头的文件；写入失败时状态栏显示导出错误。导出 SHALL NOT 修改曲库、队列或歌单。

#### Scenario: 导出过滤后的曲库

- **WHEN** 曲库按标题排序并搜索过滤出两首曲目，用户在曲目列表按 `w`
- **THEN** 写出 `<数据目录>/exports/Library.m3u`（中文界面为 `音乐库.m3u`），按显示顺序只包含这两首曲目，状态栏显示导出路径

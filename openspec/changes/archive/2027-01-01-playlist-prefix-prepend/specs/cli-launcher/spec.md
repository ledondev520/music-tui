## ADDED Requirements

### Requirement: 歌单头部插入命令行

命令行 SHALL 支持 `--playlist-prepend <名称> --track <路径>…`：把对应曲库曲目按参数顺序插入歌单头部（位置 0，跳过已在歌单中的曲目），打印 `Prepended N tracks to <名称>`，`--dry-run` 打印 `Would prepend N tracks to <名称>` 且不写入。命令行 SHALL 支持 `--prepend-playlist <源> --into-playlist <目标>`：把源歌单曲目（可配合 `--query` / `--sort-by` / `--limit`）按顺序插入目标歌单头部，跳过已在目标中的曲目，目标歌单不存在时创建（重名追加数字后缀），打印 `Prepended N tracks into <目标>` 或 `Would prepend N tracks into <目标>`。两模式与其他一次性模式互斥；缺少名称、路径或目的地时退出 2。

#### Scenario: 头部插入曲目

- **WHEN** 歌单 Road 为 [Beta] 且用户运行 `--playlist-prepend Road --track /m/a.mp3`
- **THEN** Road 顺序变为 [Alpha, Beta] 并输出 `Prepended 1 tracks to Road`

#### Scenario: 歌单头部合并去重

- **WHEN** 源歌单含 [Alpha, Beta]、目标歌单含 [Beta, Gamma] 且用户运行 `--prepend-playlist Source --into-playlist Target`
- **THEN** Target 顺序变为 [Alpha, Beta, Gamma] 并输出 `Prepended 1 tracks into Target`

#### Scenario: 参数校验

- **WHEN** 用户只传 `--playlist-prepend Road` 缺少 `--track`，或只传 `--prepend-playlist Source` 缺少 `--into-playlist`
- **THEN** 命令以 2 退出并输出可读错误

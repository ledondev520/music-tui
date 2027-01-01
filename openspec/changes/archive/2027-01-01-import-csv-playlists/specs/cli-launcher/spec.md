## ADDED Requirements

### Requirement: CSV 曲目列表导入

`--import-playlist`、`--import-all-playlists`、`--import-queue` 与 `--import-queue-next` SHALL 同时接受 `.m3u` 与 `.csv` 曲目列表：`.csv` 文件按标准 CSV 解析（支持双引号字段与转义），首行若含 `path` 列（大小写不敏感）则取该列，否则取最后一列作为曲目路径；相对路径 SHALL 相对列表文件所在目录解析，绝对路径与 URL 原样保留；重复路径 SHALL 去重并保持首次出现顺序，无法解析的 CSV SHALL 报错并退出非 0。`--import-all-playlists <目录>` SHALL 同时扫描 `.m3u` 与 `.csv` 文件，并以去掉扩展名的文件基名应用 `--import-name` 模板。

#### Scenario: 导入 CSV 歌单

- **WHEN** `mix.csv` 首行为 `artist,title,path` 且包含两行曲目路径，用户运行 `--import-playlist mix.csv`
- **THEN** 创建名为 `mix` 的歌单并包含两首匹配曲目并输出 `Imported 2 tracks into mix`

#### Scenario: 批量目录混合格式

- **WHEN** 目录内同时有 `a.m3u` 与 `b.csv`，用户运行 `--import-all-playlists <目录>`
- **THEN** 两个文件都作为歌单导入，摘要计数包含两者

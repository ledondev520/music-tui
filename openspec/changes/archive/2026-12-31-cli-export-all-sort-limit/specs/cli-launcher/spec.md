## ADDED Requirements

### Requirement: 批量导出过滤排序截断命令行

命令行 SHALL 允许 `--export-all-playlists`（含 `--export-dir`、`--absolute`）配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：对每个歌单先按查询过滤、再按共享曲库排序语义排序、最后截断为前 N 首，然后按既有命名与不覆盖规则写出各自的 M3U；过滤后无匹配的歌单 SHALL 仍写出仅含 `#EXTM3U` 头的文件，摘要 `Exported N playlists to <目录>` 不变。未知 `--sort-by` 字段、空白 `--query`、非正整数 `--limit` 或与不支持的模式配对 SHALL 以 2 退出并输出可读错误。

#### Scenario: 批量导出按查询过滤并排序截断

- **WHEN** 歌单 Road 含 Gamma、Beta、Alpha，用户运行 `--export-all-playlists --export-dir /tmp/out --query "a" --sort-by title --limit 2`
- **THEN** `/tmp/out` 下 Road 对应的 M3U 依次包含 Alpha、Beta 两首并按既有规则命名，打印 `Exported N playlists to /tmp/out` 并退出 0
- **WHEN** 某个歌单没有任何曲目匹配 `--query`
- **THEN** 仍为该歌单写出仅含 `#EXTM3U` 头的文件

#### Scenario: 参数错误

- **WHEN** 用户运行 `--export-all-playlists --sort-by nope`、`--export-all-playlists --query " "` 或 `--export-all-playlists --limit 0`
- **THEN** 以 2 退出并输出可读错误

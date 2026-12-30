## ADDED Requirements

### Requirement: 歌单导出 M3U

歌单列表层触发 `playlist.export_m3u` SHALL 将光标选中的歌单（列表过滤生效时为显示光标对应的真实歌单）导出为 M3U 文件：文件首行为 `#EXTM3U`，之后每首曲目依次写出一行 `#EXTINF:<时长秒数>,<艺术家 - 标题>`（艺术家为空时仅标题）与一行文件路径；导出包含仍存在于曲库的全部曲目并保持歌单顺序，空歌单也导出仅含文件头的文件。默认导出位置 SHALL 为数据目录下 `exports/<安全化歌单名>.m3u`，文件名中的路径分隔符与控制字符 SHALL 被替换为 `_`，同名文件 SHALL 被覆盖；写入 SHALL 采用临时文件加替换的原子方式。导出完成后状态栏 SHALL 显示包含导出路径的本地化瞬态提示（2 秒自动清除）；失败时显示本地化错误提示。导出 SHALL NOT 修改歌单内容或播放状态。

#### Scenario: 导出歌单

- **WHEN** 歌单选中的歌单包含曲目 A、B，用户触发 `playlist.export_m3u`
- **THEN** 数据目录的 `exports/<歌单名>.m3u` 文件包含 `#EXTM3U`、两行 `#EXTINF` 与两行曲目路径，顺序为 A、B
- **AND** 状态栏显示包含导出路径的本地化成功提示

#### Scenario: 空歌单导出

- **WHEN** 用户对空歌单触发 `playlist.export_m3u`
- **THEN** 导出文件只包含 `#EXTM3U` 头
- **AND** 状态栏显示成功提示

#### Scenario: 文件名安全化

- **WHEN** 歌单名称包含 `/`、`\` 或控制字符
- **THEN** 导出文件名中的这些字符替换为 `_`
- **AND** 文件仍然创建成功

#### Scenario: 过滤态导出真实歌单

- **WHEN** 歌单列表过滤生效且光标指向某匹配歌单，用户触发 `playlist.export_m3u`
- **THEN** 导出的是该歌单在完整列表中的真实歌单

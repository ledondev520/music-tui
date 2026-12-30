## ADDED Requirements

### Requirement: 导出过滤后的歌单

歌单列表层触发 `playlist.export_filtered` SHALL 在列表搜索过滤生效时，把过滤结果中的每个匹配歌单分别导出为 `<数据目录>/exports/<安全化歌单名>.m3u`（与 `playlist.export_m3u` 相同格式），文件名冲突时依次追加数字后缀避免覆盖；过滤未生效时 SHALL 导出光标选中的单个歌单。导出完成后状态栏 SHALL 显示包含歌单数量与目标目录的本地化瞬态提示（2 秒自动清除）；过滤结果为空时 SHALL 不改动任何文件并显示本地化无匹配提示；写出失败时 SHALL 显示本地化错误提示。导出 SHALL NOT 修改歌单数据、列表过滤或光标位置。

#### Scenario: 过滤态批量导出

- **WHEN** 歌单列表过滤生效且匹配 2 个歌单时用户触发 `playlist.export_filtered`
- **THEN** exports 目录下生成 2 个对应 M3U 文件，内容与各自单歌单导出一致
- **AND** 状态栏显示导出数量与目录

#### Scenario: 无过滤时导出选中歌单

- **WHEN** 歌单列表没有过滤时用户触发 `playlist.export_filtered`
- **THEN** 仅导出光标选中的歌单

#### Scenario: 文件名冲突与空结果

- **WHEN** 目标文件已存在或过滤没有匹配歌单时用户触发 `playlist.export_filtered`
- **THEN** 已存在文件不被覆盖（新文件使用数字后缀）
- **AND** 空结果时不写文件并显示无匹配提示

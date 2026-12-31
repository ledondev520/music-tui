## ADDED Requirements

### Requirement: 缺失文件列表过滤排序与截断

命令行 SHALL 允许 `--missing-files` 与 `--missing-files-json` 配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：先按与 `--search` 相同的查询语义筛选缺失曲目，再按 `title`、`artist`、`album`、`format`、`year`、`duration` 或 `added` 稳定排序（与曲库排序规则一致），最后只输出前 N 条；文本行的 `<N> missing files` 摘要、行内容与 JSON 数组均为处理后的结果，未提供时行为不变。非法字段、非正 `--limit`、空白查询或与其他不支持的模式同用 SHALL 以退出码 2 退出；模式保持只读，不修改数据。

#### Scenario: 过滤排序并截断缺失文件

- **WHEN** 曲库有两首文件缺失的曲目（艺术家 X 与 Y）且用户运行 `music-tui --missing-files --query "s:X" --sort-by title --limit 1`
- **THEN** 只输出 X 的缺失曲目行，摘要为 `1 missing files`
- **WHEN** 用户运行 `--missing-files-json --query "s:X" --limit 1`
- **THEN** JSON 数组只含 1 个 X 的缺失曲目对象

#### Scenario: 参数错误

- **WHEN** 用户运行 `--missing-files --sort-by genre` 或 `--missing-files --limit 0` 或 `--missing-files --query " "`
- **THEN** 以退出码 2 退出并输出可读错误

## ADDED Requirements

### Requirement: 设置列表过滤排序与截断

命令行 SHALL 允许 `--list-settings` 与 `--list-settings-json` 配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：`--query` 以空格分隔的每个词项 SHALL 大小写不敏感地同时匹配设置键或值（全部词项都命中才保留）；`--sort-by` 取 `key`（默认，键升序）或 `value`（值升序，值相同按键升序）；`--limit <N>` 只保留前 N 项；文本行与 JSON 对象均为处理后的结果，未提供时行为不变。非法字段、非正 `--limit`、空白查询或与其他不支持的模式同用 SHALL 以退出码 2 退出。

#### Scenario: 过滤排序并截断设置

- **WHEN** 设置含 `volume=0.8`、`language=zh`、`lyrics_online=1`，用户运行 `music-tui --list-settings --query lyric --limit 1`
- **THEN** 只输出 `lyrics_online<TAB>1`
- **WHEN** 用户运行 `--list-settings --sort-by value --limit 2`
- **THEN** 按键值升序输出前 2 项

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-settings --sort-by tracks` 或 `--list-settings --limit -1`
- **THEN** 以退出码 2 退出并输出可读错误

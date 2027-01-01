## ADDED Requirements

### Requirement: 分组视图导出 M3U

分组视图触发 `library.export_group_m3u` SHALL 把当前选中分组的曲目按组内顺序写出为扩展 M3U 文件到 `<数据目录>/exports/<分组名>.m3u`，状态栏显示 `Exported to <路径>`；分组名为经 `SanitizeFilename` 处理后的 `<艺术家> - <专辑>`（专辑视图）或艺术家名（艺术家视图），未知艺术家/专辑使用本地化未知标签。触发 `library.export_all_groups_m3u` SHALL 把当前视图全部分组各写出一个 M3U 文件到 `<数据目录>/exports/`，已有同名文件时不覆盖并追加 `-2`、`-3` 等后缀，状态栏显示导出的分组数与目录；无分组时 SHALL 无操作。曲库或导出目录不可写时状态栏显示导出错误。导出 SHALL NOT 修改曲库、歌单或队列。

#### Scenario: 导出选中专辑分组

- **WHEN** 曲库含艺术家 A 的专辑 Alpha（两首曲目）与艺术家 B 的专辑 Beta，用户在专辑视图选中 Alpha 后按 `w`
- **THEN** 写出 `<数据目录>/exports/A - Alpha.m3u`，内容按组内顺序包含 Alpha 的两首曲目，状态栏显示导出路径

#### Scenario: 导出艺术家分组与批量导出

- **WHEN** 用户在艺术家视图选中艺术家 A 后按 `w`
- **THEN** 写出 `<数据目录>/exports/A.m3u`，内容为该艺术家的全部曲目
- **WHEN** 用户在专辑视图按 `W` 且 `exports` 目录已存在同名文件
- **THEN** 每个分组写出一个带唯一后缀的 M3U 文件且不覆盖已有文件，状态栏显示导出的分组数与目录

#### Scenario: 无分组无操作

- **WHEN** 曲库为空时用户在分组视图按 `w` 或 `W`
- **THEN** 不写出文件也不显示导出状态

## MODIFIED Requirements

### Requirement: 搜索查询历史

应用 SHALL 在会话内记录已提交的搜索查询：每次通过搜索输入按 `Enter` 提交（播放选中项）时把当前输入文本去除首尾空白后记入历史（空串忽略；重复查询移到最前；最多保留最近 50 条）。历史 SHALL 持久化到设置键 `search_history`（JSON 字符串数组，最新在前），应用重启后恢复并沿用同样的去重与上限规则；设置值缺失、JSON 非法或含非字符串元素时 SHALL 回退为空历史。搜索输入打开时按 `Ctrl+P` SHALL 依次回填更早的历史查询并同步重算当前作用域的过滤结果，按 `Ctrl+N` SHALL 前进并在越过最新一条后恢复打开时正在输入的草稿文本；历史为空时按键不改变输入。关闭搜索后草稿不保留。

#### Scenario: 回填历史查询

- **WHEN** 用户在本地曲库依次搜索 `s:miles` 并按 `Enter`、搜索 `a:kind` 并按 `Enter`，再次按 `/` 打开搜索后按 `Ctrl+P`
- **THEN** 输入框填充 `a:kind` 且曲库列表按该查询过滤
- **WHEN** 再按一次 `Ctrl+P`
- **THEN** 输入框填充 `s:miles` 且过滤结果更新
- **WHEN** 按 `Ctrl+N` 两次
- **THEN** 输入框恢复为打开搜索时的草稿文本

#### Scenario: 去重与上限

- **WHEN** 用户依次提交 `x`、`y`、`x` 三个查询后按 `Ctrl+P`
- **THEN** 第一次回填为 `x`，再按一次为 `y`
- **WHEN** 会话内提交超过 50 条不同查询
- **THEN** 历史只保留最近 50 条

#### Scenario: 跨会话恢复与非法值回退

- **WHEN** 用户提交查询 `s:miles` 后退出并重新启动应用，再次按 `/` 后按 `Ctrl+P`
- **THEN** 输入框回填 `s:miles`
- **WHEN** 设置键 `search_history` 的值为非法 JSON
- **THEN** 启动后历史为空且按 `Ctrl+P` 不改变输入

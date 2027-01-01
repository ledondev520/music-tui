## ADDED Requirements

### Requirement: 按分组字段切换收藏命令行

命令行 SHALL 支持可重复的 `--favorite-group <字段>=<值>`，字段为 `artist`、`album`、`genre`、`album_artist`（不区分大小写），匹配 `artist` 时曲目艺术家为空回退专辑艺术家，`album`、`genre` 与 `artist` 比较不区分大小写，多条选择器取并集并去重。若并集内任一曲目已在收藏歌单中，则移除其中全部已收藏曲目并打印 `Unfavorited N tracks`；否则把全部曲目加入收藏并打印 `Favorited N tracks`；`--dry-run` 打印 `Would favorite N tracks` 或 `Would unfavorite N tracks` 且不写入。字段或值为空、字段未知、缺少选择器或与其他一次性模式混用时退出 2。

#### Scenario: 全部未收藏时加入

- **WHEN** 曲库中 2 首 Jazz 曲目均未收藏，用户运行 `--favorite-group genre=Jazz`
- **THEN** 两首曲目加入收藏并输出 `Favorited 2 tracks`

#### Scenario: 任一已收藏时整体移除

- **WHEN** 其中 1 首 Jazz 曲目已在收藏歌单中，用户运行 `--favorite-group genre=Jazz`
- **THEN** 仅移除那 1 首已收藏曲目并输出 `Unfavorited 1 tracks`

#### Scenario: 多选择器并集去重

- **WHEN** 用户传入 `--favorite-group artist=Alpha --favorite-group genre=Jazz` 且 Alpha 属于 Jazz
- **THEN** 选择器并集去重后统计曲目数不重复计数

#### Scenario: 参数校验

- **WHEN** 用户传入 `--favorite-group` 无值、`--favorite-group mood=happy` 或 `--favorite-group genre=`
- **THEN** 命令以 2 退出并输出可读错误

## ADDED Requirements

### Requirement: 按查询批量收藏与取消收藏命令行

命令行 SHALL 支持可重复的一次性模式 `--favorite-search <查询>` 与 `--unfavorite-search <查询>`：按与 `--search` / `--search-queue` 相同的共享搜索语义（字段前缀、引号短语、`-` 排除词项）匹配曲库曲目，多条查询取并集去重，分别把匹配曲目加入或移出内置收藏歌单（加入时跳过已收藏，移出时只移除已收藏），并打印 `Favorited <N> tracks` / `Unfavorited <N> tracks`；`--dry-run` SHALL 只打印 `Would favorite <N> tracks` / `Would unfavorite <N> tracks` 且不写库。查询为空或仅空白、两个旗标同时给出、与 `--favorite` / `--unfavorite` 同时给出或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 按查询批量收藏

- **WHEN** 曲库含爵士与流行曲目，用户运行 `--favorite-search g:jazz -live`
- **THEN** 流派含 jazz 且标题/专辑不含 live 的曲目全部加入收藏歌单
- **AND** 输出 `Favorited <N> tracks`

#### Scenario: 按查询批量取消收藏与预演

- **WHEN** 用户运行 `--unfavorite-search s:miles --dry-run`
- **THEN** 输出 `Would unfavorite <N> tracks` 且收藏歌单不变

#### Scenario: 非法组合

- **WHEN** 用户运行 `--favorite-search "  "` 或 `--favorite-search jazz --unfavorite-search rock` 或 `--favorite-search jazz --favorite /m/a.mp3`
- **THEN** 退出 2 并向标准错误输出可读错误

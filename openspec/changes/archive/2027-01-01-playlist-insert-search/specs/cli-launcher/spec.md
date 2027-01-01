## ADDED Requirements

### Requirement: 歌单指定位置插入查询匹配曲目命令行

命令行 SHALL 支持一次性模式 `--playlist-insert-search <歌单名>` 配合 `--query <查询>` 与 `--to-position <下标>`：按共享搜索语义匹配曲库曲目（可配合 `--sort-by` 排序与 `--limit` 截断），把结果按顺序插入歌单从 0 起始的 `下标` 位置（越界夹紧到末尾），跳过已在歌单中的曲目，打印 `Inserted <N> tracks into <歌单名> at position <下标+1>`；`--dry-run` 只打印 `Would insert ...` 预览且不改动歌单；未知歌单退出 1；缺少歌单名、`--query`、`--to-position`、下标为负或与其它歌单增删模式及其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询插入到歌单位置

- **WHEN** 歌单 Road 含 A、B，曲库中 C、D 匹配查询 `g:jazz`，用户运行 `--playlist-insert-search Road --query g:jazz --to-position 1`
- **THEN** 歌单变为 A、C、D、B 且输出 `Inserted 2 tracks into Road at position 2`

#### Scenario: 排序截断与跳过已存在

- **WHEN** 匹配集合含已在歌单中的 A 与 C、D，用户运行 `--playlist-insert-search Road --query g:jazz --sort-by title --limit 2 --to-position 0`
- **THEN** 仅按排序截断后的前 2 首参与插入，已在歌单中的 A 被跳过
- **AND** 其余曲目按顺序插到位置 1

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--playlist-insert-search Road --query jazz --to-position 0 --dry-run`
- **THEN** 输出 `Would insert <N> tracks into Road at position 1` 且歌单不变
- **WHEN** 用户运行 `--playlist-insert-search Road --query jazz`（缺少 `--to-position`）或与 `--playlist-add-search Road` 组合
- **THEN** 退出 2 并向标准错误输出可读错误

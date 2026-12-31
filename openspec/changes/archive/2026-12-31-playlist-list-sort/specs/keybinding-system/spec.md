## ADDED Requirements

### Requirement: 歌单列表排序键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.list_sort` 绑定到 `o`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 把 `o` 解析为 `playlist.list_sort`（本地曲库、队列、最近、最常播放与歌单曲目层的 `o` 仍解析为各自的排序动作）。

#### Scenario: 歌单列表按 o 排序

- **WHEN** 歌单列表层用户按 `o`
- **THEN** 解析为 `playlist.list_sort`
- **AND** README 键位表列出该绑定

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在歌单曲目层或本地曲库按 `o`
- **THEN** 分别解析为 `playlist.sort` 与 `library.cycle_sort`

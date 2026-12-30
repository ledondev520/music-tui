## ADDED Requirements

### Requirement: 歌单排序键位

键位注册表 SHALL 在歌单曲目层级作用域把 `playlist.sort` 绑定到 `o`；本地曲库与歌单列表层级 SHALL NOT 把该键解析为 `playlist.sort`（本地曲库仍解析为 `library.cycle_sort`）。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单曲目层级按 o 排序

- **WHEN** 用户在歌单曲目层级按 `o`
- **THEN** 解析为 `playlist.sort` 并切换歌单排序方式

#### Scenario: 本地曲库按 o 仍为曲库排序

- **WHEN** 用户在本地曲库按 `o`
- **THEN** 解析为 `library.cycle_sort`

#### Scenario: 歌单列表层级不触发歌单排序

- **WHEN** 用户在歌单列表层级按 `o`
- **THEN** 不解析为 `playlist.sort`

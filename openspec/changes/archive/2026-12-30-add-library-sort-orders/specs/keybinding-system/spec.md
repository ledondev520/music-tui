## ADDED Requirements

### Requirement: 本地曲库排序键位

键位注册表 SHALL 在本地曲库作用域（曲目列表、专辑/艺术家分组列表与分组视图）把 `library.cycle_sort` 绑定到 `o`；歌单作用域与浮层 SHALL NOT 解析该键位。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 曲目列表按 o 切换排序

- **WHEN** 用户在本地曲库曲目列表按 `o`
- **THEN** 解析为 `library.cycle_sort` 并切换排序方式

#### Scenario: 分组视图按 o 切换排序

- **WHEN** 用户在本地曲库专辑或艺术家分组视图按 `o`
- **THEN** 解析为 `library.cycle_sort` 并切换排序方式

#### Scenario: 歌单作用域不触发排序

- **WHEN** 用户在歌单列表或歌单曲目层按 `o`
- **THEN** 不解析为 `library.cycle_sort`

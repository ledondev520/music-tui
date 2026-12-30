## ADDED Requirements

### Requirement: 队列排序键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.sort` 绑定到 `o`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲库、歌单曲目层与其他作用域 SHALL NOT 把该作用域的 `o` 解析为 `queue.sort`（本地曲库仍解析为 `library.cycle_sort`，歌单曲目层仍解析为 `playlist.sort`）。

#### Scenario: 队列浮层按 o 排序

- **WHEN** 用户在队列浮层按 `o`
- **THEN** 解析为 `queue.sort` 并按当前循环状态排序队列
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 其他作用域 o 语义不变

- **WHEN** 用户在本地曲库或歌单曲目层按 `o`
- **THEN** 仍解析为 `library.cycle_sort` 或 `playlist.sort`

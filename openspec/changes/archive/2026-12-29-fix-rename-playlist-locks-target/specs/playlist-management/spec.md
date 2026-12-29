## MODIFIED Requirements

### Requirement: 歌单重命名

触发 `playlist.rename` SHALL 让选中的歌单进入重命名输入态；旧重命名键 `r` SHALL NOT 触发重命名。

#### Scenario: 重命名歌单

- **WHEN** 用户在歌单列表层选中歌单并触发 `playlist.rename`
- **THEN** 进入重命名输入态且原名称可编辑
- **AND** 提交后列表显示新名称

#### Scenario: 旧键不再重命名

- **WHEN** 用户在歌单列表层按 `r`
- **THEN** 不进入重命名输入态
- **AND** 歌单名称保持不变

#### Scenario: 输入期间列表变化

- **WHEN** 用户在歌单 A 上触发 `playlist.rename` 进入输入态并输入新名称，期间歌单列表刷新使光标指向歌单 B，随后提交
- **THEN** 被重命名的是歌单 A 而不是歌单 B

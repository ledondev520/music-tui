## MODIFIED Requirements

### Requirement: 歌单重命名

触发 `playlist.rename` SHALL 让选中的歌单进入重命名输入态；旧重命名键 `r` SHALL NOT 触发重命名。提交时新名称 SHALL 去除首尾空白并保持歌单 ID、曲目与顺序不变；仅当新名称未被任何其他歌单占用且不等于保留名 `favorites`（不区分大小写）时才持久化。新名称为空、被其他歌单占用或为保留名时 SHALL NOT 修改任何歌单，并在状态栏显示本地化错误提示。重命名为该歌单当前名称 SHALL 视为成功且不改变数据。

#### Scenario: 重命名歌单

- **WHEN** 用户在歌单列表层选中歌单并触发 `playlist.rename`
- **THEN** 进入重命名输入态且原名称可编辑
- **AND** 提交后列表显示新名称

#### Scenario: 重命名冲突与保留名

- **WHEN** 已存在歌单 Highway，用户在歌单 Road 上提交新名称 `Highway`
- **THEN** 两个歌单名称均保持不变且状态栏显示本地化错误提示
- **WHEN** 用户提交新名称 `favorites` 或仅空白名称
- **THEN** 歌单名称保持不变且状态栏显示本地化错误提示

#### Scenario: 重命名为自身名称

- **WHEN** 用户把歌单 Road 重命名为 `Road`（或带首尾空白的 ` Road `）
- **THEN** 重命名成功且歌单名称仍为 `Road`

#### Scenario: 旧键不再重命名

- **WHEN** 用户在歌单列表层按 `r`
- **THEN** 不进入重命名输入态
- **AND** 歌单名称保持不变

#### Scenario: 输入期间列表变化

- **WHEN** 用户在歌单 A 上触发 `playlist.rename` 进入输入态并输入新名称，期间歌单列表刷新使光标指向歌单 B，随后提交
- **THEN** 被重命名的是歌单 A 而不是歌单 B

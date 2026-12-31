## ADDED Requirements

### Requirement: 新建歌单后聚焦新歌单

在歌单列表层提交非空名称新建歌单，或在“加入歌单”浮层内联新建歌单后，歌单列表 SHALL 立即包含新歌单并把光标定位到新歌单（歌单列表过滤生效时 SHALL 定位到过滤结果中的对应显示位置；新歌单不匹配过滤时 SHALL 夹紧光标到有效范围）；名称为空白时 SHALL NOT 创建歌单且不改变光标。创建失败 SHALL NOT 修改歌单列表或光标。

#### Scenario: 列表层新建后聚焦

- **WHEN** 歌单列表含 Alpha 与 Beta 且光标位于 Alpha，用户按 `N` 输入 `Gamma` 并提交
- **THEN** 列表包含 Gamma 且光标位于 Gamma 所在行

#### Scenario: 过滤生效时新建

- **WHEN** 歌单列表过滤显示 Alpha 与 Gamma 时新建歌单 Gamma2（匹配过滤词）
- **THEN** 光标定位到 Gamma2 在过滤结果中的行

#### Scenario: 空白名称不创建

- **WHEN** 用户在新建输入态提交仅空白名称
- **THEN** 不创建歌单且光标保持不变

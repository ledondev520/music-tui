## MODIFIED Requirements

### Requirement: 撤销移除

触发 `playlist.remove_track` 移除曲目后，5 秒内触发 `playlist.undo` SHALL 将最近移除的曲目恢复到原显示位置；即使歌单此前多次移除留下位置空洞，恢复后的顺序 SHALL 与原顺序一致，且歌单位置序列连续。撤销记录 SHALL 按来源歌单隔离：当前打开的歌单不是移除发生时的歌单时，`playlist.undo` SHALL NOT 修改任何歌单，并提示撤销已过期。

#### Scenario: 撤销

- **WHEN** 用户移除一首曲目并在 5 秒内触发 `playlist.undo`
- **THEN** 该曲目回到原位置并显示恢复提示

#### Scenario: 多次移除后撤销原位

- **WHEN** 歌单为 A、B、C，先移除 A，再移除 C，然后在 5 秒内撤销 C
- **THEN** 歌单顺序为 B、C
- **AND** 各曲目 position 连续为 0、1

#### Scenario: 超时

- **WHEN** 超过 5 秒后触发 `playlist.undo`
- **THEN** 不再恢复并提示撤销已过期

#### Scenario: 跨歌单撤销不生效

- **WHEN** 用户在歌单 1 移除曲目后 5 秒内打开歌单 2 并按 `playlist.undo`
- **THEN** 歌单 1 与歌单 2 内容均不变
- **AND** 不发出恢复命令并提示撤销已过期

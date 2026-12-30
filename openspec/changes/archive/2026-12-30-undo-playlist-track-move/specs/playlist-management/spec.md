## MODIFIED Requirements

### Requirement: 撤销移除

触发 `playlist.remove_track` 移除曲目后，5 秒内触发 `playlist.undo` SHALL 将最近移除的曲目恢复到原显示位置；即使歌单此前多次移除留下位置空洞，恢复后的顺序 SHALL 与原顺序一致，且歌单位置序列连续。触发 `playlist.move_down`/`playlist.move_up` 移动、`playlist.shuffle` 或 `playlist.sort` 重排后 5 秒内触发 `playlist.undo` SHALL 恢复操作前的完整曲目顺序并持久化，光标回到操作前选中的曲目，状态栏显示本地化顺序恢复提示。撤销记录 SHALL 按来源歌单隔离且只保留最近一次移除、移动、重排或排序；当前打开的歌单不是操作发生时的歌单、已超过 5 秒或歌单曲目顺序在操作后已被改变时，`playlist.undo` SHALL NOT 修改任何歌单，并提示撤销已过期。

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

#### Scenario: 撤销歌单排序

- **WHEN** 歌单顺序为 A、B、C，用户触发 `playlist.sort` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单顺序恢复为 A、B、C 并持久化
- **AND** 光标回到排序前选中的曲目并显示顺序恢复提示

#### Scenario: 撤销歌单随机重排

- **WHEN** 用户触发 `playlist.shuffle` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单顺序恢复为重排前的完整顺序并持久化
- **AND** 显示顺序恢复提示

#### Scenario: 连续排序仅撤销最近一次

- **WHEN** 用户连续触发两次 `playlist.sort` 后在 5 秒内触发 `playlist.undo`
- **THEN** 歌单恢复到第二次排序之前的顺序

#### Scenario: 排序后歌单变更则撤销过期

- **WHEN** 用户触发 `playlist.sort` 后又移动或移除了歌单曲目，再触发 `playlist.undo`
- **THEN** 歌单保持当前顺序并提示撤销已过期

#### Scenario: 撤销歌单曲目移动

- **WHEN** 歌单顺序为 A、B、C，用户选中 B 触发 `playlist.move_down` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单顺序恢复为 A、B、C 并持久化
- **AND** 光标回到 B 并显示顺序恢复提示

#### Scenario: 越界移动不覆盖撤销记录

- **WHEN** 用户将歌单曲目下移后选中首项触发 `playlist.move_up`，再触发 `playlist.undo`
- **THEN** 歌单恢复到下移之前的顺序


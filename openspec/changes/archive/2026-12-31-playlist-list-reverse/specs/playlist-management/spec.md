## ADDED Requirements

### Requirement: 歌单列表反转

歌单列表层（`playlist.list`）的 `playlist.list_reverse`（`V`）SHALL 把收藏之外的全部歌单在列表中的顺序反转并立即持久化，内置收藏歌单 SHALL 固定在首位；光标 SHALL 跟随反转前选中的歌单（选中收藏时保持在收藏），过滤生效时 SHALL 按反转后的顺序重算过滤结果且作用于真实歌单；状态栏 SHALL 显示含反转歌单数的本地化瞬态提示。收藏之外的歌单不超过 1 个时 SHALL 为静默 no-op（不改变顺序、不覆盖既有撤销快照、不显示提示）。反转 SHALL 纳入 5 秒撤销窗口（`playlist.undo_delete`），撤销恢复反转前的完整顺序并把光标定位到反转前选中的歌单；窗口过期或列表在反转后被修改时 SHALL 提示已过期且不改变顺序。

#### Scenario: 反转歌单列表

- **WHEN** 歌单列表为 Favorites、A、B、C，用户在歌单列表层选中 B 按 `V`
- **THEN** 顺序变为 Favorites、C、B、A 并持久化，光标仍停留在 B，状态提示 `Reversed 3 playlists`（中文 `已反转 3 个歌单`）

#### Scenario: 撤销反转

- **WHEN** 反转后 5 秒内用户按 `u`
- **THEN** 顺序恢复为 Favorites、A、B、C 并持久化，光标停在反转前选中的歌单

#### Scenario: 收藏固定与 no-op

- **WHEN** 歌单列表为 Favorites、A、B，用户选中收藏按 `V`，或收藏之外只有 1 个歌单时按 `V`
- **THEN** 选中收藏时 Favorites 仍在首位且其余顺序反转为 B、A；仅 1 个非收藏歌单时列表、撤销快照与状态消息均不变

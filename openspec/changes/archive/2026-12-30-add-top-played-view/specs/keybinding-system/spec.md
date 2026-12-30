## MODIFIED Requirements

### Requirement: 最终键位映射

注册表 SHALL 把下列 ActionID 绑定到所列物理键：`library.view_tracks` / `library.view_albums` / `library.view_artists` → `1` / `2` / `3`；`queue.open` → `4`；`library.top_played` → `6`；`queue.append` → `e`；`queue.insert_next` → `E`；`queue.move_down` / `queue.move_up` → `J` / `K`；`queue.play_selected` → `Enter`；`playlist.new` → `N`；`playlist.rename` → `F2`；`playback.next` → `n`；`lyrics.offset_earlier` / `lyrics.offset_later` → `[` / `]` 与 `,` / `.`。

#### Scenario: 新键生效

- **WHEN** 用户在曲目列表按 `4`
- **THEN** 队列面板打开
- **AND** 按 `Q` 无任何效果

#### Scenario: 最常播放键

- **WHEN** 用户按 `6`
- **THEN** 解析为 `library.top_played` 并打开最常播放浮层

#### Scenario: 入队键区分

- **WHEN** 用户选中曲目分别按 `e` 与 `E`
- **THEN** `e` 追加到队尾
- **AND** `E` 插到下一首播放

#### Scenario: 队列移动键

- **WHEN** 用户在队列浮层分别按 `J` 与 `K`
- **THEN** 分别触发 `queue.move_down` 与 `queue.move_up`
- **AND** 浮层保持打开

#### Scenario: 队列播放键

- **WHEN** 队列浮层打开且用户按 `Enter`
- **THEN** 触发 `queue.play_selected`
- **AND** 浮层关闭

#### Scenario: 新建键不与下一曲冲突

- **WHEN** 用户在歌单列表层按 `N`
- **THEN** 进入新建歌单流程
- **AND** 按 `n` 触发下一曲而不新建歌单

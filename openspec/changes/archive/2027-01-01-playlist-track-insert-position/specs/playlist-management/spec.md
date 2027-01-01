## ADDED Requirements

### Requirement: 在指定位置插入歌单曲目

存储层 SHALL 提供 `InsertTrackAtPosition(playlistID, trackID, position)`：曲目不在歌单中时把它插入到 `position`（0 起始，夹紧到 `[0, 当前曲目数]`，越界视为末尾），原有位于该位置及之后的曲目顺序后移一位并保持位置连续；曲目已在歌单中时 SHALL 不移动、不重复并返回 false。歌单曲目增删与移动的既有行为不受影响。

#### Scenario: 插入到歌单开头与中间

- **WHEN** 歌单为 A、B、C，依次调用 `InsertTrackAtPosition(pl, D, 0)` 与 `InsertTrackAtPosition(pl, E, 2)`
- **THEN** 歌单顺序为 D、A、E、B、C

#### Scenario: 已存在与越界位置

- **WHEN** 对已包含 B 的歌单调用 `InsertTrackAtPosition(pl, B, 0)`，或对 `position = 99` 插入新曲目
- **THEN** 前者不改变顺序并返回 false
- **AND** 后者把曲目追加到歌单末尾

## ADDED Requirements

### Requirement: 最近播放浮层可用

应用 SHALL 提供最近播放浮层，可从任意主视图打开与关闭；浮层 SHALL 为模态并覆盖当前视图，SHALL NOT 新增顶层 Tab 或占位页面。

#### Scenario: 任意视图打开最近播放

- **WHEN** 用户在曲库、分组或歌单视图触发 `replay.open`
- **THEN** 最近播放浮层显示在当前视图之上
- **AND** 顶栏 Tab 仍仅包含 Library 与 Playlists

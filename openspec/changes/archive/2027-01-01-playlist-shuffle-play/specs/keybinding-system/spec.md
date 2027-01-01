## ADDED Requirements

### Requirement: 歌单列表随机播放键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.shuffle_play` 绑定到 `S`：按下后加载选中歌单曲目并以随机顺序从头播放（使用与 `playlist.reverse` 相同的可注入随机源），不修改已保存的歌单顺序；空歌单或空列表无操作；帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 S 随机播放

- **WHEN** 歌单列表光标位于含 3 首曲目的歌单，用户按 `S`
- **THEN** 解析为 `playlist.shuffle_play` 并以打乱后的曲目顺序从头播放
- **AND** 歌单在数据库中的保存顺序保持不变

#### Scenario: 空歌单无操作

- **WHEN** 光标位于空歌单，用户按 `S`
- **THEN** 不播放也不修改歌单，状态栏提示歌单为空

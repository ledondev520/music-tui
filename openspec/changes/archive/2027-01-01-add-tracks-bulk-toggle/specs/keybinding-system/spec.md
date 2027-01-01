## ADDED Requirements

### Requirement: 歌单添加曲目面板全部切换

歌单曲目层的添加曲目面板（input.addtracks 作用域）SHALL 把 `Ctrl+A` 绑定到 `playlist.add_tracks_toggle_all`：若当前列出（按搜索过滤与格式偏好）的曲目中存在尚未加入歌单的曲目，则把列出的全部曲目加入歌单；否则把列出的全部曲目移出歌单；结果为空时无操作；操作与逐条 `Enter` 使用相同的会话增量与持久化，按 `Esc` 关闭时汇总提示准确反映添加与移除数量；帮助与快捷键表 SHALL 列出该绑定。

#### Scenario: 全部添加

- **WHEN** 歌单已含 A，添加曲目面板列出 A、B、C，用户按 `Ctrl+A`
- **THEN** B、C 被加入歌单，A 保持不变，`Esc` 汇总提示添加 2 首

#### Scenario: 再次按全部移出

- **WHEN** 列出曲目均已加入歌单后用户再次按 `Ctrl+A`
- **THEN** 列出的曲目全部被移出歌单

#### Scenario: 空结果无操作

- **WHEN** 搜索过滤没有任何匹配曲目，用户按 `Ctrl+A`
- **THEN** 歌单与会话增量均不变

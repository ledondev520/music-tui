## MODIFIED Requirements

### Requirement: 播放页展示

播放器面板 SHALL 显示当前曲目标题、艺术家、专辑、进度条与时间；过长文本 SHALL 以跑马灯方式滚动；播放中行 SHALL 使用渐变色高亮；曲目信息浮层 SHALL 通过 `library.track_info` 展示当前视图选中曲目的完整元数据：Local 曲目列表取列表光标曲目、歌单曲目层级取歌单光标曲目、Albums / Artists 分组视图取选中分组的第一首曲目；仅当当前视图没有选中曲目时 SHALL 回退展示正在播放曲目。当当前曲目存在非零歌词偏移且为同步歌词时，播放器界面（状态栏）SHALL 显示偏移徽标。当曲目存在播放统计（播放次数大于 0）时，浮层 SHALL 在元数据下方额外展示该曲目的累计播放次数与最近播放时间（本地化相对时间）；无统计记录时 SHALL NOT 显示这两行。

#### Scenario: 播放页显示非零歌词偏移徽标

- **WHEN** 当前曲目为同步歌词且偏移不为 0
- **THEN** 状态栏显示带符号的偏移徽标

#### Scenario: 长标题滚动

- **WHEN** 当前曲目标题宽度超过可用显示宽度
- **THEN** 标题在播放器中按跑马灯滚动
- **AND** 不截断列表中的其他列

#### Scenario: 查看曲目信息

- **WHEN** 用户在曲目列表触发 `library.track_info`
- **THEN** 浮层展示该曲目的路径、格式、时长与标签元数据

#### Scenario: 查看曲目播放统计

- **WHEN** 曲目已有播放记录，用户在任意曲目列表选中该曲目并触发 `library.track_info`
- **THEN** 浮层展示该曲目的累计播放次数与最近播放时间

#### Scenario: 无播放记录不显示统计

- **WHEN** 曲目从未播放过，用户触发 `library.track_info`
- **THEN** 浮层不显示播放次数与最近播放行

#### Scenario: 查看非播放选中曲目的信息

- **WHEN** 曲目 A 正在播放，用户在 Local 曲目列表选中曲目 B 并触发 `library.track_info`
- **THEN** 浮层展示曲目 B 的元数据
- **AND** 不展示曲目 A 的元数据

#### Scenario: 歌单曲目层级查看选中曲目信息

- **WHEN** 用户在歌单曲目层级选中某首曲目并触发 `library.track_info`
- **THEN** 浮层展示该歌单选中曲目的元数据
- **AND** 不展示 Local 列表光标指向的曲目

#### Scenario: 分组视图查看选中分组信息

- **WHEN** 用户在 Albums 或 Artists 分组视图选中一个分组并触发 `library.track_info`
- **THEN** 浮层展示该分组第一首曲目的元数据

#### Scenario: 迷你播放器长歌词截断

- **WHEN** 当前歌词行显示宽度超过迷你播放器面板可用宽度
- **THEN** 歌词预览按面板宽度截断并显示省略号
- **AND** 面板布局不因长歌词而错位或溢出

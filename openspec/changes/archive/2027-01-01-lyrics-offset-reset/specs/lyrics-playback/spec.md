## ADDED Requirements

### Requirement: 重置当前曲目歌词偏移

在歌词偏移按键可用的作用域（全屏播放器与曲目列表）SHALL 提供动作 `lyrics.reset_offset` 绑定按键 `Z`：触发时把当前曲目的歌词偏移归零、立即刷新歌词高亮索引、删除该曲目已保存的偏移设置（不再出现在 `--list-lyrics-offsets` 输出中），并在状态栏显示 `Lyrics offset reset`（中文为 `歌词偏移已重置`）约 2 秒。无同步歌词时 SHALL 保持既有提示“仅同步歌词支持时间偏移”且不改动偏移；没有当前曲目时 SHALL 静默无副作用。该动作 SHALL 不影响其他曲目的偏移。

#### Scenario: 重置已调整的偏移

- **WHEN** 当前曲目同步歌词已保存 +1.5s 偏移，用户在曲目列表或全屏播放器按 `Z`
- **THEN** 偏移变为 0，歌词高亮按无偏移时间计算
- **AND** 状态栏显示 `Lyrics offset reset`
- **AND** 该曲目的偏移设置键被删除，`--list-lyrics-offsets` 不再列出它

#### Scenario: 纯文本歌词与其他曲目不受影响

- **WHEN** 当前曲目为纯文本歌词时按 `Z`
- **THEN** 状态栏提示仅同步歌词支持时间偏移且不修改任何设置
- **AND** 其他曲目已保存的偏移保持不变

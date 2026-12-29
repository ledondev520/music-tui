# lyrics-playback Specification

## Purpose
定义歌词时间轴偏移与同步行为，让用户能校正与音频不完全对齐的歌词。偏移按曲目独立保存，纯文本歌词不参与偏移。

## Requirements

### Requirement: 歌词偏移调整

同步歌词下，触发 `lyrics.offset_earlier` SHALL 将歌词提前 0.5 秒，触发 `lyrics.offset_later` SHALL 延后 0.5 秒；范围限制在 ±30 秒；调整后当前高亮行立即更新。全屏歌词视图中 `,` 与 `.` SHALL 分别为两者的等效键；列表视图 SHALL 使用 `[` 与 `]`。

#### Scenario: 延后

- **WHEN** 用户触发 `lyrics.offset_later`
- **THEN** 歌词时间轴延后 500ms
- **AND** 当前高亮行按新偏移重新计算

#### Scenario: 边界

- **WHEN** 偏移已达 +30 秒再触发 `lyrics.offset_later`
- **THEN** 偏移保持 +30 秒

#### Scenario: 全屏等效键

- **WHEN** 用户在全屏同步歌词视图按 `,` 或 `.`
- **THEN** 偏移分别按 `lyrics.offset_earlier` 与 `lyrics.offset_later` 调整
- **AND** 不打开设置面板

#### Scenario: 列表层等效键

- **WHEN** 用户在曲目列表按 `[` 或 `]`
- **THEN** 偏移分别按 `lyrics.offset_earlier` 与 `lyrics.offset_later` 调整
- **AND** 按 `,` 打开设置面板

### Requirement: 偏移持久化

每首曲目的偏移 SHALL 独立保存并在下次播放同一曲目时恢复；恢复的偏移值 SHALL 限制在 ±30 秒内，非法或缺失的保存值 SHALL 视为 0。曲目从曲库移除并由曲库同步清理后，其持久化偏移记录 SHALL 被一并删除，不得长期保留指向不存在曲目的孤儿偏移项。

#### Scenario: 恢复偏移

- **WHEN** 用户为曲目设置偏移后重启应用并播放同一曲目
- **THEN** 偏移值被恢复

#### Scenario: 不同曲目

- **WHEN** 用户切换到另一首曲目
- **THEN** 使用该曲目自己的偏移值

#### Scenario: 恢复偏移超出范围

- **WHEN** 持久化的曲目偏移值大于 +30 秒或小于 -30 秒
- **THEN** 播放该曲目时恢复的偏移被夹紧为 +30 秒或 -30 秒
- **AND** 不出现溢出或异常跳变

#### Scenario: 曲目移除后清理偏移

- **WHEN** 用户为曲目设置偏移，随后该曲目文件被删除并执行曲库同步
- **THEN** 该曲目的持久化偏移记录被删除
- **AND** 其他仍在曲库中的曲目偏移保持不变

### Requirement: 浏览定位使用偏移

全屏歌词浏览中触发 `lyrics.seek_line` SHALL 使用调整后的时间定位。

#### Scenario: 定位

- **WHEN** 偏移为 +2 秒且用户定位到某行并触发 `lyrics.seek_line`
- **THEN** 播放位置跳到该行时间加上偏移

### Requirement: 纯文本歌词忽略偏移

无时间戳的纯文本歌词 SHALL 忽略所有偏移动作及其等效键，并保持进度驱动的滚动行为。

#### Scenario: 纯文本下按键

- **WHEN** 当前歌词无时间戳且用户触发偏移动作或按下等效键
- **THEN** 歌词显示不变且给出仅同步歌词支持偏移的提示

### Requirement: 过期歌词结果处理

切换曲目、重新播放同一曲目、停止播放或曲目被移除后，之前发起的在途歌词请求结果 SHALL 被丢弃，不得覆盖当前曲目的歌词内容或进度、不得提前结束当前请求的加载状态；旧请求 SHALL 在状态重置时被取消。

#### Scenario: 同曲目重新播放时丢弃旧结果

- **WHEN** 曲目 A 的歌词请求仍在进行中，用户重新播放曲目 A 并在新请求完成后收到旧请求的取消错误
- **THEN** 已加载的曲目 A 歌词保持不变
- **AND** 新请求的加载状态不受旧消息影响

#### Scenario: 切歌后旧请求不提前结束加载

- **WHEN** 曲目 A 的歌词请求被取消后用户切到曲目 B，曲目 A 的过期响应到达
- **THEN** 曲目 B 的歌词加载状态与内容保持不变

#### Scenario: 停止播放取消在途请求

- **WHEN** 歌词请求进行中用户停止播放或当前曲目被移除
- **THEN** 在途请求被取消，后续过期响应不改变清空后的歌词状态

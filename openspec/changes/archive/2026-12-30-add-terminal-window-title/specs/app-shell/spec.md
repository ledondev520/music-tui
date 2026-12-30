## ADDED Requirements

### Requirement: 终端窗口标题

应用 SHALL 随当前播放曲目与播放状态更新终端窗口标题（OSC 2），使后台标签页或窗口切换器显示当前曲目。无曲目时标题 SHALL 为 `music-tui`；有曲目时 SHALL 包含播放状态标记、曲目标题与艺术家并以 ` — music-tui` 结尾。标题 SHALL 仅在期望值变化时下发，避免重复序列。

#### Scenario: 无曲目

- **WHEN** 应用启动且没有可恢复的曲目
- **THEN** 终端窗口标题为 `music-tui`

#### Scenario: 播放曲目

- **WHEN** 一首标题为 Title、艺术家为 Artist 的曲目开始播放
- **THEN** 终端窗口标题变为 `▶ Title · Artist — music-tui`

#### Scenario: 暂停曲目

- **WHEN** 正在播放的曲目被暂停
- **THEN** 终端窗口标题变为 `⏸ Title · Artist — music-tui`

#### Scenario: 停止或播完

- **WHEN** 播放列表顺序播放结束或用户触发媒体停止
- **THEN** 终端窗口标题不包含曲目信息（回到 `music-tui`）

#### Scenario: 不重复下发

- **WHEN** 期望标题与最近一次已下发标题相同
- **THEN** 不返回窗口标题更新命令

# Design: 低覆盖辅助函数测试

## 桩播放器
`audio.Player` 可直接构造为空值（`&audio.Player{}`），但流位置/时长需要真实流。`internal/audio` 现有测试已用内存 WAV 经 `PlaySource` 启动播放，不依赖 ALSA 设备（speaker 空实现）。TUI 测试采用同一路径：写入内存 WAV 文件 → `PlaySource(LocalSource{Path})` → `Seek`/`Pause` 驱动真实 `Position`/`Duration`/`State`，从而覆盖 `cmdSeek` 夹紧、`cmdSeekAndResume` 的 Resume、`cmdTogglePause` 播放↔暂停、`cmdPlayPrev` 选中位置、`stopPlayer` 停止、`cmdQuit` 序列。若构造 WAV 失败则该用例 t.Skip，其余 nil-player 分支始终覆盖。

## 退出顺序
`cmdQuit` 返回 `tea.Sequence`（`sequenceMsg`），同步执行第一个 Cmd 后断言播放器状态为 Stopped 且会话已写入 store，再断言第二个 Cmd 返回 `tea.Quit`。

## 风险
- 随机模式 `nextUntriedCandidate` 依赖 `shuffleIDs`，测试固定 `shuffleIDs` 后确定性验证。
- `applyPlaylistFilter` 依赖 `a.mqRow`（通过 `syncPlaylistTrackMarquee`），测试需初始化 marquee。

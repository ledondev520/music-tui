## Context

所有 handler 均可通过包内 test-facing 入口（`handleSettingsKey`、`handleFullscreenKey`、`handleSearchKey`、`handleNameInputKey` 等）直接触发；设置类测试用临时 SQLite（`store.Open`）验证持久化键值。

## Goals / Non-Goals

- Goals：覆盖设置字段循环与持久化、全屏维护、搜索动作、歌单输入与内联添加、队列入队与跑马灯推进。
- Non-Goals：不涉及真实音频设备；不测试需 p2chip 的转换执行。

## Decisions

- 测试构造 `testApp()` 后按需补 `st`、`mqTitle/mqArtist/mqAlbum`、`settingsInput/musicDirInput/nameInput/addInput`（`textinput.New()`）。
- 设置面板测试断言 `store.KeyLanguage`、`KeyFormatPreference`、`KeyIconSet`、`KeyMusicDir`、`KeyChip8Options` 写入值与内存状态。
- 全屏浏览测试直接调用 `handleFullscreenKey` 并使用 `lines`/`offset` 断言 `browseCenterIdx` 边界。
- 队列 `enqueueCursor` 用 `localTrackListCtx()` 驱动。
- Marquee `Tick` 对短文本无操作、长文本在 `marqueePauseTicks` 后前进并在回绕时重置。

## Risks / Trade-offs

- 低风险：仅新增测试。

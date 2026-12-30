# Design

## 存储

`ClearHistory()` 执行单条 `DELETE FROM play_history`，返回错误（nil 表示成功）。不改 schema、不触及其他表。

## 浮层与键位

- 新动作 `replay.clear` → `C`，仅注册在 `overlay.recent` 作用域，避免与曲库/歌单/队列键冲突（队列浮层 `queue.clear` 同样是 `C`，但作用域不同）。
- `handleRecentAction` 处理 `actionReplayClear`：有历史时调用 `cmdClearHistory()`（Cmd 内写库，成功后返回 `historyClearedMsg{}`），`Update` 收到后清空 `recentTracks`、`recentCursor=0`、`ovlScrollRow=0`，设置状态栏提示及其过期时间。同步清空内存列表，使下一帧立即显示空态，无需等待数据库往返。
- `footerHints(scopeOverlayRecent)` 按历史长度动态选择：非空 `{replay.play_selected, replay.clear, replay.close}`；空 `{replay.close}`，与队列浮层一致（`TestEmptyQueueFooterOnlyClose` 的同类规则）。
- 清空后再次播放曲目会重新写入历史（`RecordPlay` 不受影响）。

## 规格与文档

- `playback-history` 增加 Requirement「清空播放历史」，覆盖：`replay.clear` 清空历史、浮层显示空态、不影响 playback/歌单、空历史时 footer 仅保留关闭、清空后新播放重新记录。
- `keybinding-system` 的「最近播放键位绑定」补充 `replay.clear` → `C`（在浮层作用域内）及 `C` 不泄漏到其他视图。

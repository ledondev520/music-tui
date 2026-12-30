# Design

## 存储

- 追加 migration v5（不修改已发布迁移）：
  - `CREATE TABLE IF NOT EXISTS play_history (id INTEGER PRIMARY KEY AUTOINCREMENT, track_id TEXT NOT NULL, played_at INTEGER NOT NULL)`；
  - `CREATE INDEX IF NOT EXISTS idx_play_history_played ON play_history(played_at DESC, id DESC)`。
- `RecordPlay(trackID)` 在单事务中：删除该曲目已有记录 → 插入新记录（`played_at = UnixNano` 秒级亦可用 `Unix()`；同秒内按 `id DESC` 保证最新在前）→ 裁剪 `id` 不在最新 200 条内的行。
- `RecentTracks(limit)` 用 `JOIN tracks` 跳过缺失曲目，按 `played_at DESC, id DESC` 排序并 `GROUP BY track_id` 取每首最近一次，返回 `[]library.Track`。limit ≤ 0 时默认取 200。
- `PruneMissing` 追加 `DELETE FROM play_history WHERE track_id NOT IN (SELECT id FROM tracks)`，与 `playlist_tracks` 清理保持一致。

## 状态与时钟

- 记录时机：`playResultMsg` 且 `err == nil && msg.track != nil` 时，经 `tea.Cmd` 调用 `st.RecordPlay(track.ID)`（写库只在 Cmd goroutine，`Update` 只更新内存状态）。
- 浮层数据：`App.RecentState{history []library.Track, historyCursor int, historyLoaded bool}`；打开浮层时 `cmdLoadHistory()` 异步读取并返回 `historyLoadedMsg{tracks}`，`Update` 写入并夹紧光标。重新打开时刷新，确保最新顺序。
- `historyCursor` 语义与队列浮层一致：夹紧到 `[0, len-1]`，滚动用 `scrollOverlayToCursor`。
- 播放中标记：`Track.ID == currentTrack.ID` 时行前显示 `iconPlaying()`（宽度 2 列，与队列序号列对齐）。

## 键位

- 新动作：`replay.open` → `5`（`scopeGlobal`，与 `queue.open` → `4` 并列）、`replay.close` → `Esc`（`scopeOverlayRecent`）、`replay.play_selected` → `Enter`（`scopeOverlayRecent`）。
- 导航沿用已有 `nav.*` 绑定，把 `scopeOverlayRecent` 加入 `actionNavDown/Up/Top/Bottom/PageDown/PageUp` 的 scopes（与 `scopeOverlayQueue` 并列）。
- 浮层作用域 `scopeOverlayRecent` 加入 `activeScopes` 的第 3 层（overlay 层）与 `footerSlots`：`{actionReplayPlaySel, actionReplayClose}`；`shortSlots` 不涉及（浮层无 T1）。
- `dispatchAction` 新增 `top == scopeOverlayRecent` → `handleRecentAction`；`globalAction` 新增 `actionReplayOpen` 打开浮层并加载历史；`closeOverlay` 复用。

## 渲染

- `renderRecentOverlay()` 模仿 `renderQueueOverlay`：`overlayInnerW(idealOverlayW, minOverlayW)`、标题图标 `iconHistory()` + `T("history_title")`、分隔线、懒渲染行（`renderScrollableOverlayLazy`）、footer chips。
- 行格式：`序号(≥2 位, 右对齐) + 2 空格 + 标题 · 艺术家`，选中行 `text/surface0`，非选中 `subtext0`；播放中行在序号列显示 `iconPlaying()` 替代序号？为保持与队列简单一致，序号列用 `▶ ` 前缀（可选）。决定：播放中行在标题前加 `iconPlaying()+" "`（2 列），序号仍显示，避免宽度歧义。
- Ascii 无色输出：复用 `writeStyledOpen` + `profile` 判断（TrueColor 写 SGR，Ascii 纯文本）。
- TrueColor/ANSI256/ANSI 的过宽行回退 `ansiStyled(padRight(...))` 与队列一致。

## 规格职责

- `playback-history` 为新能力规格（记录、去重、上限、孤儿清理、浮层交互與空态）。
- `app-shell` 的浮层可见性/模态要求补充最近播放浮层；`keybinding-system` 的最终键位映射补充 `replay.*`。

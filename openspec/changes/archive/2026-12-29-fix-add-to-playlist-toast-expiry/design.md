## Context

`statusMsgDuration` 为 2 秒；`tickMsg` 分支在 `!a.statusMsgExpiry.IsZero() && time.Now().After(a.statusMsgExpiry)` 时清空 `statusMsg`。`actionConfirm` 分支漏设 `statusMsgExpiry`，而 `playlist_removed_detail` / `undo_restored` / `playlist_duplicate` 等同类提示都设置了。启动空曲库的 `no_tracks_hint` 属于持久引导文案，故意不设过期时间。

## Decisions

- 在 `actionConfirm` 设置 `statusMsgExpiry = time.Now().Add(statusMsgDuration)`，与其余瞬态提示一致。
- 保留 `seedLibraryTracks` 的 `no_tracks_hint` 永久提示语义，不设过期时间。

## Risks / Trade-offs

- 无。

## Context

`[` / `]` 在两个作用域绑定 `actionOffsetEarlier` / `actionOffsetLater`：`scopeFullscreen`（`[ / ,`、`] / .`）与 `scopeTracklist`（`[`、`]`），由 `globalAction` 处理并调用 `adjustLyricsOffset(±500ms)`：检查 `a.currentTrack` 与 `a.synced && len(a.lines) > 0`，夹紧 ±30s，`syncLyricsActive()` 刷新高亮，`saveLyricsOffset()` 写入 `lyrics_offset.<id>` 设置键，状态栏 `lyrics_offset_status` 显示 `%+.1fs`。`--list-lyrics-offsets` 列出所有 `lyrics_offset.` 前缀设置（值非空即列出，包括 `0`）。`--clear-lyrics-offsets` 删除全部前缀键。

## Decisions

1. **键位**：`Z`（“zero”记忆，`Validate` 中无冲突；作用域 `scopeFullscreen` 与 `scopeTracklist` 与 `[`/`]` 一致）。
2. **行为**：`resetLyricsOffset()`：无当前曲目静默；无同步歌词提示 `lyrics_offset_synced_only`；否则 `a.offset = 0`，`syncLyricsActive()`，删除该曲目的持久化键（`st.DeleteSettings(lyricsOffsetKey(id))`），状态栏 `Lyrics offset reset` / `歌词偏移已重置`。若原本偏移已是 0 仍重置并提示（无副作用）。
3. **文案**：`hint_offset_reset` / `action_reset_offset` / `lyrics_offset_reset`。
4. **测试**：偏移 → `Z` → `a.offset == 0`、设置键被删除、状态栏文案、高亮索引回到无偏移状态；纯文本歌词提示 `lyrics_offset_synced_only` 且不改设置；无当前曲目时静默。

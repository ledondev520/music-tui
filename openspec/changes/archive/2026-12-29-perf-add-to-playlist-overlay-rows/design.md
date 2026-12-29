## Context

`renderScrollableOverlayLazy(titleRows, total, rowAt, hintRows, innerW)` 已存在（队列浮层在用）：`total` 为逻辑行数，`rowAt(i)` 只在可见窗口内被调用，`total==0` 时以 `rowAt(0)` 渲染空态行。

## Decisions

- `renderAddToPlaylistOverlay` 的非新建分支：`total := len(a.ovlPlaylists)`；`rowAt(i)` 在 `total==0` 时返回原空态行 `"  " + styleOverlayMuted.Render(T("playlist_empty"))`，否则按 `i` 取歌单并渲染选中/未选中行（`padRight("  "+iconCursor()+" "+name, innerW)` 或 `padRight("    "+name, innerW)`）。
- 新建态（`a.overlayCreating`）行数固定 3 行，保持 `renderScrollableOverlay` 不变。
- 行为保持：可见行输出与原实现逐字节一致（现有 golden `add-to-playlist.golden`、导航测试与宽度测试均需通过）；新增基准与「仅构建可见行」测试。

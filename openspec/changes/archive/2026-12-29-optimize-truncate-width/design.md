# Design

- `ansi.Truncate(s, maxW, "…")` 的尾串计入宽度：库实现是若 `strWidth(s) <= maxW` 返回原串，否则在 `maxW - width(tail)` 内截断并附 tail。
- 保留 `maxW <= 1` 返回 `"…"` 的分支与 `strWidth(s) <= maxW` 快路径，避免行为差异并省去库内部重复计算。
- 不改变任何调用点；`render_lyrics.go` / `render_tab_playlist.go` / `render_tab_groups.go` / `render_tracklist_shared.go` / `render_statusbar.go` / `render_overlays.go` 的调用签名不变。
- 基准对比：改动前后各跑 `BenchmarkViewNormal10K -benchmem -benchtime=200x`。

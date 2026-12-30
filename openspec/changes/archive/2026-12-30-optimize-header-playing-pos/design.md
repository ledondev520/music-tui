## Context

`renderSharedTrackList` 头部：

```go
if a.currentTrack != nil && ctx.PlayingPos(a.currentTrack.ID) >= 0 {
    countText = fmt.Sprintf("  "+T("library_count_playing"), ctx.PlayingPos(a.currentTrack.ID)+1, total)
}
```

`PlayingPos` 在歌单语境下 O(n) 线性扫描，调用了两次。

## Decisions

- 先 `pos := -1; if a.currentTrack != nil { pos = ctx.PlayingPos(a.currentTrack.ID) }`，再用 `pos >= 0` 分支与 `pos+1` 格式化。

## Risks

- 无行为差异，输出逐字节一致。

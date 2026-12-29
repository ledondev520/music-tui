# Proposal

## Why

`library.MatchesQuery` 无任何调用者（TUI 搜索已迁到 `internal/tui/search.go` 的 `trackMatchesQuery`），且其语义（仅 Title/Artist/AlbumArtist/Album，不区分前缀）已与规格不一致。保留死代码会误导读者以为仍是搜索契约的一部分。

## What Changes

- 删除 `internal/library/track.go` 的 `MatchesQuery`。
- 不改变任何行为（无调用者）。

## Capabilities

无。

## Impact

- 仅 `internal/library/track.go`。
